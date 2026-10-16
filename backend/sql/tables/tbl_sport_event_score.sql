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

CREATE INDEX ix_sport_event_score_sport_meet_id_code ON tbl_sport_event_score (sport_meet_id, code);
CREATE INDEX ix_sport_event_score_sport_event_id ON tbl_sport_event_score (sport_event_id);

COMMENT ON TABLE tbl_sport_event_score IS '比赛得分';

COMMENT ON COLUMN tbl_sport_event_score.id IS '主键Id';
COMMENT ON COLUMN tbl_sport_event_score.sport_meet_id IS '运动会';
COMMENT ON COLUMN tbl_sport_event_score.sport_event_id IS '比赛';
COMMENT ON COLUMN tbl_sport_event_score.code IS '号码';
COMMENT ON COLUMN tbl_sport_event_score.grade IS '年级#type:AthleteGrade';
COMMENT ON COLUMN tbl_sport_event_score.class_num IS '班级';
COMMENT ON COLUMN tbl_sport_event_score.gender IS '性别#type:AthleteGender';
COMMENT ON COLUMN tbl_sport_event_score.name IS '姓名';
COMMENT ON COLUMN tbl_sport_event_score.score IS '得分';
COMMENT ON COLUMN tbl_sport_event_score.rank IS '名次';
COMMENT ON COLUMN tbl_sport_event_score.create_time IS '创建时间';
COMMENT ON COLUMN tbl_sport_event_score.update_time IS '更新时间';

-- ---------------------------------------------------------------------------
-- SQLite
-- ---------------------------------------------------------------------------

-- 比赛得分
CREATE TABLE tbl_sport_event_score
(
    id             INTEGER NOT NULL, -- 主键Id
    sport_meet_id  INTEGER NOT NULL, -- 运动会
    sport_event_id INTEGER NOT NULL, -- 比赛
    code           TEXT    NOT NULL, -- 号码
    grade          INTEGER NOT NULL, -- 年级#type:AthleteGrade
    class_num      INTEGER NOT NULL, -- 班级
    gender         INTEGER NOT NULL, -- 性别#type:AthleteGender
    name           TEXT    NOT NULL, -- 姓名
    score          REAL    NOT NULL, -- 得分
    "rank"         INTEGER NOT NULL, -- 名次
    create_time    TIMESTAMP     NOT NULL, -- 创建时间
    update_time    TIMESTAMP     NOT NULL, -- 更新时间

    CONSTRAINT pk_sport_event_score_id PRIMARY KEY (id)
);

CREATE INDEX ix_sport_event_score_sport_meet_id_code ON tbl_sport_event_score (sport_meet_id, code);
CREATE INDEX ix_sport_event_score_sport_event_id ON tbl_sport_event_score (sport_event_id);

