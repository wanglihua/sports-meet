CREATE TABLE tbl_sport_event_score
(
    id             BIGINT         NOT NULL,
    sport_meet_id  BIGINT         NOT NULL,
    sport_event_id BIGINT         NOT NULL,
    code           VARCHAR(255)   NOT NULL,
    grade          INT            NOT NULL,
    class_num      INT            NOT NULL,
    gender         INT            NOT NULL,
    name           VARCHAR(255)   NOT NULL,
    score          DECIMAL(18, 2) NOT NULL,
    rank           INT            NOT NULL,
    create_time    TIMESTAMP      NOT NULL,
    update_time    TIMESTAMP      NOT NULL,

    CONSTRAINT pk_sport_event_score_id PRIMARY KEY (id)
);


CREATE INDEX ix_sport_event_score_sport_meet_id ON tbl_sport_event_score (sport_meet_id);
CREATE INDEX ix_sport_event_score_sport_event_id ON tbl_sport_event_score (sport_event_id);

