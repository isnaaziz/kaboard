package kafka

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"kaboard/internal/model"

	"github.com/twmb/franz-go/pkg/kadm"
	"github.com/twmb/franz-go/pkg/kmsg"
)

var principalName = regexp.MustCompile(`^[A-Za-z0-9._@+\-]{1,128}$`)

func (c *Cluster) Principals(ctx context.Context) (model.KafkaUsers, error) {
	creds, err := c.admin.DescribeUserSCRAMs(ctx)
	if err != nil {
		return model.KafkaUsers{}, err
	}
	users := map[string]*model.KafkaUser{}
	get := func(name string) *model.KafkaUser {
		if users[name] == nil {
			users[name] = &model.KafkaUser{Name: name, Mechanisms: []string{}, Grants: []model.KafkaGrant{}}
		}
		return users[name]
	}
	for _, u := range creds {
		if u.Err != nil {
			continue
		}
		p := get(u.User)
		for _, ci := range u.CredInfos {
			p.Mechanisms = append(p.Mechanisms, ci.Mechanism.String())
		}
	}

	var out model.KafkaUsers
	acls, err := c.admin.DescribeACLs(ctx, kadm.NewACLs().AnyResource().Allow().AllowHosts().Deny().DenyHosts().Operations().ResourcePatternType(kadm.ACLPatternAny))
	if err == nil {
		for _, r := range acls {
			if r.Err != nil {
				err = wrap(r.Err, r.ErrMessage)
				break
			}
			for _, a := range r.Described {
				name, ok := strings.CutPrefix(a.Principal, "User:")
				if !ok {
					continue
				}
				op := a.Operation.String()
				if a.Permission == kmsg.ACLPermissionTypeDeny {
					op = "DENY " + op
				}
				addGrant(get(name), strings.ToLower(a.Type.String()), a.Name, strings.ToLower(a.Pattern.String()), op)
			}
		}
	}
	if err != nil {
		out.ACLError = err.Error()
	}

	out.Users = make([]model.KafkaUser, 0, len(users))
	for _, p := range users {
		out.Users = append(out.Users, *p)
	}
	slices.SortFunc(out.Users, func(a, b model.KafkaUser) int { return strings.Compare(a.Name, b.Name) })
	return out, nil
}

func addGrant(p *model.KafkaUser, resource, name, pattern, op string) {
	for i, g := range p.Grants {
		if g.Resource == resource && g.Name == name && g.Pattern == pattern {
			p.Grants[i].Operations = append(g.Operations, op)
			return
		}
	}
	p.Grants = append(p.Grants, model.KafkaGrant{Resource: resource, Name: name, Pattern: pattern, Operations: []string{op}})
}

func (c *Cluster) SetCredential(ctx context.Context, user string, req model.KafkaCredential) error {
	if !principalName.MatchString(user) {
		return fmt.Errorf("%w: username must be 1-128 chars of letters, digits, '.', '_', '@', '+' or '-'", ErrInvalid)
	}
	if len(req.Password) < 8 {
		return fmt.Errorf("%w: password must be at least 8 characters", ErrInvalid)
	}
	mech := kadm.ScramSha512
	switch req.Mechanism {
	case "", "SCRAM-SHA-512":
	case "SCRAM-SHA-256":
		mech = kadm.ScramSha256
	default:
		return fmt.Errorf("%w: mechanism must be SCRAM-SHA-256 or SCRAM-SHA-512", ErrInvalid)
	}
	res, err := c.admin.AlterUserSCRAMs(ctx, nil, []kadm.UpsertSCRAM{{User: user, Mechanism: mech, Iterations: 8192, Password: req.Password}})
	if err != nil {
		return err
	}
	return res.Error()
}

func (c *Cluster) DeletePrincipal(ctx context.Context, user string) error {
	creds, err := c.admin.DescribeUserSCRAMs(ctx, user)
	if err != nil {
		return err
	}
	var del []kadm.DeleteSCRAM
	for _, ci := range creds[user].CredInfos {
		del = append(del, kadm.DeleteSCRAM{User: user, Mechanism: ci.Mechanism})
	}
	if len(del) > 0 {
		res, err := c.admin.AlterUserSCRAMs(ctx, del, nil)
		if err != nil {
			return err
		}
		if err := res.Error(); err != nil {
			return err
		}
	}
	p := "User:" + user
	return deleteACLs(c.admin.DeleteACLs(ctx, kadm.NewACLs().AnyResource().Allow(p).AllowHosts().Deny(p).DenyHosts().Operations().ResourcePatternType(kadm.ACLPatternAny)))
}

func (c *Cluster) AddGrant(ctx context.Context, user string, g model.KafkaGrant) error {
	b, err := grantACLs(user, g)
	if err != nil {
		return err
	}
	if len(g.Operations) == 0 {
		return fmt.Errorf("%w: at least one operation is required", ErrInvalid)
	}
	ops := make([]kadm.ACLOperation, 0, len(g.Operations))
	for _, o := range g.Operations {
		op, err := kmsg.ParseACLOperation(o)
		if err != nil || op == kadm.OpAny || op == kadm.OpUnknown {
			return fmt.Errorf("%w: unknown operation %q", ErrInvalid, o)
		}
		ops = append(ops, op)
	}
	res, err := c.admin.CreateACLs(ctx, b.Allow("User:"+user).Operations(ops...))
	if err != nil {
		return err
	}
	for _, r := range res {
		if r.Err != nil {
			return wrap(r.Err, r.ErrMessage)
		}
	}
	return nil
}

func (c *Cluster) RemoveGrant(ctx context.Context, user string, g model.KafkaGrant) error {
	b, err := grantACLs(user, g)
	if err != nil {
		return err
	}
	p := "User:" + user
	return deleteACLs(c.admin.DeleteACLs(ctx, b.Allow(p).AllowHosts().Deny(p).DenyHosts().Operations()))
}

func grantACLs(user string, g model.KafkaGrant) (*kadm.ACLBuilder, error) {
	if !principalName.MatchString(user) {
		return nil, fmt.Errorf("%w: invalid username", ErrInvalid)
	}
	if g.Name == "" {
		return nil, fmt.Errorf("%w: resource name is required", ErrInvalid)
	}
	b := kadm.NewACLs()
	switch g.Resource {
	case "topic":
		b.Topics(g.Name)
	case "group":
		b.Groups(g.Name)
	default:
		return nil, fmt.Errorf("%w: resource must be topic or group", ErrInvalid)
	}
	switch g.Pattern {
	case "literal", "":
		b.ResourcePatternType(kadm.ACLPatternLiteral)
	case "prefixed":
		b.ResourcePatternType(kadm.ACLPatternPrefixed)
	default:
		return nil, fmt.Errorf("%w: pattern must be literal or prefixed", ErrInvalid)
	}
	return b, nil
}

func deleteACLs(res kadm.DeleteACLsResults, err error) error {
	if err != nil {
		return err
	}
	var errs []error
	for _, r := range res {
		errs = append(errs, wrap(r.Err, r.ErrMessage))
		for _, d := range r.Deleted {
			errs = append(errs, wrap(d.Err, d.ErrMessage))
		}
	}
	return errors.Join(errs...)
}
