create table public.metrics
(
    id          varchar(128) not null
        constraint metrics_pk
            primary key,
    created     timestamp    not null,
    updated     timestamp,
    metric_type varchar(128) not null,
    delta       integer,
    value       double precision,
    hash        varchar,
    constraint metric_value_or_delta_not_null_check
        check (num_nonnulls(metrics.value, metrics.delta) = 1)
);

create index metrics_updated_index
    on public.metrics (updated);

