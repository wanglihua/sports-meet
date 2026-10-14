CREATE TABLE tbl_sport_event
(
    id          BIGINT       NOT NULL,
    name        VARCHAR(255) NOT NULL,
    grade       INT          NOT NULL,
    type        INT          NOT NULL,
    order_num   INT          NOT NULL,
    create_time TIMESTAMP    NOT NULL,
    update_time TIMESTAMP    NOT NULL,

    CONSTRAINT pk_sport_event_id PRIMARY KEY (id)
);
