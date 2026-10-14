CREATE TABLE tbl_sport_meet
(
    id          BIGINT       NOT NULL,
    name        VARCHAR(255) NOT NULL,
    current     BOOLEAN      NOT NULL,
    create_time TIMESTAMP    NOT NULL,
    update_time TIMESTAMP    NOT NULL,

    CONSTRAINT pk_sport_meet_id PRIMARY KEY (id)
);

