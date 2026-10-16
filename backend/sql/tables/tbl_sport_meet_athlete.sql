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

CREATE INDEX ix_sport_meet_athlete_sport_meet_id_code ON tbl_sport_meet_athlete (sport_meet_id, code);

COMMENT ON TABLE tbl_sport_meet_athlete IS '运动员';

COMMENT ON COLUMN tbl_sport_meet_athlete.id IS '主键Id';
COMMENT ON COLUMN tbl_sport_meet_athlete.sport_meet_id IS '运动会';
COMMENT ON COLUMN tbl_sport_meet_athlete.grade IS '年级#type:AthleteGrade';
COMMENT ON COLUMN tbl_sport_meet_athlete.class_num IS '班级';
COMMENT ON COLUMN tbl_sport_meet_athlete.gender IS '性别#type:AthleteGender';
COMMENT ON COLUMN tbl_sport_meet_athlete.code IS '号码';
COMMENT ON COLUMN tbl_sport_meet_athlete.name IS '姓名';
COMMENT ON COLUMN tbl_sport_meet_athlete.create_time IS '创建时间';
COMMENT ON COLUMN tbl_sport_meet_athlete.update_time IS '更新时间';

-- ---------------------------------------------------------------------------
-- SQLite
-- ---------------------------------------------------------------------------

-- 运动员
CREATE TABLE tbl_sport_meet_athlete
(
    id            INTEGER NOT NULL, -- 主键Id
    sport_meet_id INTEGER NOT NULL, -- 运动会
    grade         INTEGER NOT NULL, -- 年级#type:AthleteGrade
    class_num     INTEGER NOT NULL, -- 班级
    gender        INTEGER NOT NULL, -- 性别#type:AthleteGender
    code          TEXT    NOT NULL, -- 号码
    name          TEXT    NOT NULL, -- 姓名
    create_time   TIMESTAMP     NOT NULL, -- 创建时间
    update_time   TIMESTAMP     NOT NULL, -- 更新时间

    CONSTRAINT pk_sport_meet_athlete_id PRIMARY KEY (id)
);

CREATE INDEX ix_sport_meet_athlete_sport_meet_id_code ON tbl_sport_meet_athlete (sport_meet_id, code);