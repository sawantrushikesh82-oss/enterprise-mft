#!/bin/sh
set -eu

SFTP_USERS="${SFTP_USERS:-partner:1001}"
AUTHORIZED_KEYS_DIR="${SFTP_AUTHORIZED_KEYS_DIR:-/etc/sftp/authorized_keys}"

mkdir -p /run/sshd /sftp/users
chmod 755 /sftp /sftp/users

if ! getent group sftpusers >/dev/null; then
    groupadd --system sftpusers
fi

for spec in $(printf "%s" "$SFTP_USERS" | tr ',' ' '); do
    username="$(printf "%s" "$spec" | cut -d ':' -f 1)"
    uid="$(printf "%s" "$spec" | cut -d ':' -f 2)"

    if ! id "$username" >/dev/null 2>&1; then
        useradd \
            --uid "$uid" \
            --gid sftpusers \
            --home-dir "/sftp/users/$username" \
            --shell /usr/sbin/nologin \
            "$username"
    fi

    user_root="/sftp/users/$username"
    mkdir -p "$user_root/in" "$user_root/out" "/home/$username/.ssh"

    chown root:root "$user_root"
    chmod 755 "$user_root"

    chown root:sftpusers "$user_root/in"
    chmod 730 "$user_root/in"

    chown root:sftpusers "$user_root/out"
    chmod 750 "$user_root/out"

    if [ -f "$AUTHORIZED_KEYS_DIR/$username.pub" ]; then
        cp "$AUTHORIZED_KEYS_DIR/$username.pub" "/home/$username/.ssh/authorized_keys"
        chown -R "$username:sftpusers" "/home/$username/.ssh"
        chmod 700 "/home/$username/.ssh"
        chmod 600 "/home/$username/.ssh/authorized_keys"
    fi
done

ssh-keygen -A
exec "$@"
