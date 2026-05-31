FROM debian:bookworm-slim

RUN apt-get update \
    && apt-get install -y --no-install-recommends openssh-server ca-certificates \
    && rm -rf /var/lib/apt/lists/*

RUN mkdir -p /run/sshd /etc/sftp/authorized_keys /sftp/users

COPY sshd_config /etc/ssh/sshd_config
COPY entrypoint.sh /usr/local/bin/sftp-entrypoint
RUN chmod +x /usr/local/bin/sftp-entrypoint

EXPOSE 22

ENTRYPOINT ["/usr/local/bin/sftp-entrypoint"]
CMD ["/usr/sbin/sshd", "-D", "-e"]
