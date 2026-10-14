CREATE TABLE tbl_sport_meet_athlete
(
    id            BIGINT       NOT NULL,
    sport_meet_id BIGINT       NOT NULL,
    grade         INT          NOT NULL,
    class_num     INT          NOT NULL,
    gender        INT          NOT NULL,
    code          VARCHAR(255) NOT NULL,
    name          VARCHAR(255) NOT NULL,
    create_time   TIMESTAMP    NOT NULL,
    update_time   TIMESTAMP    NOT NULL,

    CONSTRAINT pk_sport_meet_athlete_id PRIMARY KEY (id)
);
