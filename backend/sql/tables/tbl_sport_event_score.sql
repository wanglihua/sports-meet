CREATE TABLE tbl_sport_event_score
(
    id          BIGINT       NOT NULL,
    name        VARCHAR(255) NOT NULL,
    rank        INT          NOT NULL,
    create_time TIMESTAMP    NOT NULL,
    update_time TIMESTAMP    NOT NULL,

    CONSTRAINT pk_sport_event_score_id PRIMARY KEY (id)
);
