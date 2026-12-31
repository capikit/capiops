# Recipes

Ready tasks for common jobs, to copy and change. To use one:

1. Copy it to a file in `tasks/`, and change the names and values to yours.
2. See what it would do, as in `cops run update --check`.
3. If it is what you want, run it again without `--check`.

When a recipe has `from:` or `ssh_keys:`, that file has to be in the `files/` directory of the project. There are also [templates](tasks.md#start-from-a-template), which capiops copies for you.

## Look at every host

For a quick look, you do not need a task. This shows the free disk space, the services that failed and the last lines of the log of nginx:

```bash
cops exec all -- 'df -h / | tail -1'
cops exec all -- 'systemctl --failed --no-legend'
cops exec web --sudo -- 'journalctl -u nginx -n 20 --no-pager'
```

## Update the packages

It works on servers that use `apt` and on the ones that use `dnf`, because each step runs only where its program exists. At the end, it says which hosts need a reboot. Only the ones with `apt`, like Debian and Ubuntu, leave the file that tells this.

```yaml
# tasks/update.yaml
- name: update
  description: Updates the packages and says if a reboot is needed
  hosts: all
  sudo: true
  steps:
    - name: update with apt
      run: |
        export DEBIAN_FRONTEND=noninteractive
        apt-get update -q
        apt-get upgrade -y -q
      if: command -v apt-get

    - name: update with dnf
      run: dnf upgrade -y
      if: command -v dnf

    - name: say if it needs a reboot
      run: echo "${{ host.name }} needs a reboot"
      if: test -e /var/run/reboot-required
```

Start with a single host, and then do the others: `cops run update --on web1`.

## Create a user with your key

The user signs in with your SSH key, without a password. Put the **public** key, the one that ends in `.pub`, in `files/keys.pub`.

```yaml
# tasks/user.yaml
- name: user
  description: Creates a user that signs in with a key
  hosts: all
  sudo: true
  steps:
    - name: user of the deploy
      user:
        name: deploy
        state: present
        ssh_keys: keys.pub
```

## Configure nginx without taking the site down

Put your configuration in `files/site.conf`. Before nginx uses it, `nginx -t` checks it. If there is a mistake, the task stops there and the site stays up with the old configuration.

```yaml
# tasks/nginx.yaml
- name: nginx
  description: Configures nginx
  hosts: web
  sudo: true
  steps:
    - name: install nginx
      package:
        name: nginx
        state: installed

    - name: config
      copy:
        from: site.conf
        to: /etc/nginx/conf.d/site.conf

    - name: check the config
      run: nginx -t

    - name: start nginx
      service:
        name: nginx
        state: running
        at_boot: true

    - name: reload nginx
      service:
        name: nginx
        state: reloaded
      if_changed: config
```

If `nginx -t` fails, the wrong file is already on the host, so do not restart nginx by hand. Fix the file and run the task again: the reload that was left pending happens then.

## Update only an old version

The first step reads the version that is installed. The update runs only if it is not the one in `wanted`, and the app restarts only if it was updated.

```yaml
# tasks/update-app.yaml
- name: update-app
  description: Updates the app if it is not the version we want
  hosts: web
  sudo: true
  vars: { wanted: "2.4" }
  steps:
    - name: version
      run:
        script: "cat /opt/app/VERSION 2>/dev/null || true"
        read_only: true
      save_as: current

    - name: update
      run: /opt/app/update.sh ${{ wanted }}
      if: test "${{ saved.current }}" != "${{ wanted }}"

    - name: restart
      service:
        name: app
        state: restarted
      if_changed: update
```

## Run an application with Docker Compose

Put your `compose.yaml` in `files/`, and save the password with `cops vault set db_password`. You can run this task as many times as you want, because `docker compose up -d` recreates only what changed.

```yaml
# tasks/app.yaml
- name: app
  description: Starts the application
  hosts: web
  sudo: true
  vars: { dir: /opt/app }
  steps:
    - name: compose file
      copy:
        from: compose.yaml
        to: "${{ dir }}/compose.yaml"

    - name: password of the database
      file:
        path: ${{ dir }}/.env
        content: |
          DB_PASSWORD=${{ vault.db_password }}
        mode: "0600"
        state: present

    - name: start the application
      run: |
        cd "${{ dir }}"
        docker compose pull --quiet
        docker compose up -d
        docker compose ps
```

## Schedule a backup

Write the script of your backup in `files/backup.sh`. The task sends it to the hosts and makes `cron` run it every day at 3 am.

```yaml
# tasks/backup.yaml
- name: backup
  description: Daily backup at 3 am
  hosts: all
  sudo: true
  steps:
    - name: script of the backup
      copy:
        from: backup.sh
        to: /usr/local/bin/backup.sh
        mode: "0755"

    - name: every day at 3 am
      cron:
        name: backup
        schedule: "0 3 * * *"
        run: /usr/local/bin/backup.sh
        state: present
```

## Install a program that is not in the packages

The task downloads the program from its site, opens the file and puts the program where the system finds it.

```yaml
# tasks/program.yaml
- name: program
  description: Installs a program from its site
  hosts: all
  sudo: true
  vars: { version: 1.2.3 }
  steps:
    - name: download
      http:
        url: https://example.com/program-${{ version }}.tar.gz
        download_to: /opt/program/${{ version }}.tar.gz

    - name: open the file
      archive:
        path: "/opt/program/${{ version }}.tar.gz"
        to: "/opt/program/${{ version }}"

    - name: put it in the path
      link:
        path: /usr/local/bin/program
        target: "/opt/program/${{ version }}/program"
        state: present
```

To update the program, change `version` and run the task again. The old version stays on the host, so to go back you only need to change `version` again.
