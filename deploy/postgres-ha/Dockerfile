FROM postgres:17-bookworm

RUN apt-get -o Acquire::Retries=3 update \
    && apt-get -o Acquire::Retries=3 install -y --no-install-recommends python3-venv \
    && rm -rf /var/lib/apt/lists/* \
    && python3 -m venv /opt/patroni \
    && /opt/patroni/bin/pip install --no-cache-dir --retries 4 'patroni[etcd3,psycopg3]==4.1.6' \
    && chmod 0700 /var/lib/postgresql/data

COPY postgres-ha/patroni.yaml /etc/patroni/patroni.yaml
COPY --chmod=755 postgres-ha/entrypoint.sh /usr/local/bin/autoeda-patroni
COPY --chmod=755 postgres-ha/post-bootstrap.sh /usr/local/bin/autoeda-post-bootstrap
COPY --chmod=755 provision-role.sh /usr/local/bin/autoeda-provision-role
ENV PATH="/opt/patroni/bin:${PATH}"
USER postgres
ENTRYPOINT ["/usr/local/bin/autoeda-patroni"]
CMD []
