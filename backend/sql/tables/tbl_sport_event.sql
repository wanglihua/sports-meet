CREATE TABLE tbl_sport_event
(
    id            BIGINT       NOT NULL,
    sport_meet_id BIGINT       NOT NULL,
    name          VARCHAR(255) NOT NULL,
    grade         INT          NOT NULL,
    gender        INT          NOT NULL,
    type          INT          NOT NULL,
    order_num     INT          NOT NULL,
    create_time   TIMESTAMP    NOT NULL,
    update_time   TIMESTAMP    NOT NULL,

    CONSTRAINT pk_sport_event_id PRIMARY KEY (id),
    CONSTRAINT fk_sport_meet_event_meet_id FOREIGN KEY (sport_meet_id) REFERENCES tbl_sport_meet (id)
);

CREATE INDEX ix_sport_event_sport_meet_id ON tbl_sport_event (sport_meet_id);