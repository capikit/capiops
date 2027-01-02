# Ways to sign in

Everybody begins with a username, or an e-mail, and a password. On [a server](server.md), each person can add a passkey or a second step, and a company can use the accounts that it already has.

| | For | Who turns it on |
|---|---|---|
| [Passkey](#passkey) | Sign in with the finger, the face or the PIN of the device | Each person |
| [Second step](#second-step) | Ask for a code of the phone after the password | Each person |
| [OpenID Connect](#openid-connect) | Sign in with Keycloak, Entra ID, Authentik and others | An admin |
| [Directory (LDAP)](#directory-ldap) | Sign in with Active Directory, OpenLDAP and others | An admin |

The password goes on working, also when you have a passkey. There is no login with social networks.

## Passkey

In the web interface, open **Settings** and press **Add a passkey**. Type your password, and your device asks for the finger, the face or its PIN. From then on, the page to sign in has the button **Sign in with a passkey**, which asks for no name and no password.

Add one for each device. If you lose a device, sign in with another way and delete its passkey in the same place.

**A passkey only works when the server has a name**, because browsers do not take one for an address made of numbers. [Give it a name](server.md#a-name-without-the-warning) first. A passkey belongs to that name: if the name changes, add it again.

## Second step

In **Settings**, press **Turn on** beside **Second step**. Read the picture with an app of codes, like Google Authenticator, Aegis or Bitwarden, and type the code that it shows.

Then the page shows 10 reserve codes, only once. Each one is good for one time, for when you do not have the phone. **Keep them outside of the phone.**

Who signs in with a passkey is not asked for the code, because the device already checked who it is.

If you lost the phone and the reserve codes, ask an admin for [another invitation](users.md#who-lost-the-password). The owner [gets a code in the server](server.md#if-the-owner-loses-the-password).

## The login of a company

With it, nobody needs another password, and the groups of the company say what each person can do. You can use OpenID Connect, a directory, or both.

An admin of all projects sets it up in **Settings**, in **Access to the server**, **Login of a company**, or in the terminal:

```bash
cops config edit sign_in
```

This opens an example in your editor. When you save, capiops asks for the secret, tries everything, and only then keeps it. If something is wrong, nothing changes.

### OpenID Connect

**1.** In the provider, create a client for capiops. It asks for the address to come back to, which is the one of your server with `/auth/callback` at the end:

```
https://my-home.duckdns.org:7070/auth/callback
```

If people open the server by more than one address, add one line for each.

**2.** Tell capiops where the provider is:

```yaml
oidc:
  title: My company
  issuer: https://keycloak.example.com/realms/company
  client: capiops
```

The page to sign in now has the button **Sign in with My company**.

Two more fields are only for who needs them. `groups_claim` is the name of the field where the provider sends the groups, when it is not `groups`. `ca` is the certificate of the company, in PEM, when the provider uses one that the company signed itself.

### Directory (LDAP)

People type the name and the password of the company in the same page as always. The first time, their full name and e-mail come from the company, and can be changed here later.

```yaml
ldap:
  address: ldaps://ldap.example.com
  account: cn=reader,dc=example,dc=com
  base: dc=example,dc=com
  login: uid
```

| Field | What it is |
|---|---|
| `address` | The directory. With `ldap://`, capiops only goes on if the directory accepts to encrypt the connection (StartTLS) |
| `account` | An account that can search. It only needs to read, and to see `entryUUID` or, in Active Directory, `objectGUID`: capiops knows each person by it, and not by the name |
| `base` | Where the people and the groups are |
| `login` | The attribute with the name that people type. It is `uid` if you do not say it, and `sAMAccountName` in Active Directory |
| `ca` | The certificate of the company, in PEM, when it signs its own |

Who has a password of capiops signs in only with that one, and never with the one of the directory.

### What each group can do

```yaml
groups:
  - group: infra
    role: admin
  - group: support
    role: operator
    projects: [shop]
    tasks: [restart-nginx]
```

The [roles](users.md#what-each-role-can-do) are the ones of any user. Without `projects`, the group is for all of them. In a directory, a group is `support` or all of its name, like `cn=support,ou=groups,dc=example,dc=com`. **A group that gives the role `admin` or the vault needs all of its name**, because another group of the directory can have the same short one.

- **Who is in no group of the list does not come in.**
- **If two groups speak of the same project, the first of the list counts.**
- **The groups are read each time that the person signs in**, and take the place of what you changed for them in **Users**.
- **Without `groups`, everybody of the company can come in**, and can do nothing until an admin says so in **Users**.

### People who already have a user

capiops never gives a user to somebody of the company only because the name is the same. If your user already exists, sign in with your password, open **Settings** and press **Connect** beside **Login of your company**. With a directory there is nothing to connect: you go on with your password of capiops.

The groups change nothing for who connected this way. They go on with what an admin gave them.

### When somebody leaves the company

They cannot sign in anymore. What they left open ends by itself:

| | Ends in |
|---|---|
| The browsers | 12 hours at most |
| The keys of their terminals, programs and AI agents | 7 days at most after the last time they signed in |

To end everything now, delete the user:

```bash
cops user delete maria
```

Somebody who is still in the company and uses only the terminal has to sign in with the browser once a week. The same key works again after that.

When you change the groups, the new ones count at once for everybody. When you take the login out, or change it to another provider, who came in with it is out at once.

### Many wrong passwords

Many directories close the account of a person after some wrong passwords. So capiops stops asking the directory after 3 of them, until an hour passes without another one. In a browser where the person signed in before, there is one more try.

For this to keep the account open, the directory has to allow at least 5 wrong passwords, and count them for an hour or less.

### If the login of the company stops

Who has a password of capiops, like the owner, comes in as always. The log of the server says what is wrong: `sudo cops server logs`.

To turn it off, press **Take out** in **Settings**, in **Access to the server**, or run `cops config reset sign_in`.
