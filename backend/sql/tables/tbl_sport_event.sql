CREATE TABLE tbl_sport_event
(
    id            BIGINT       NOT NULL,
    sport_meet_id BIGINT       NOT NULL,
    name          VARCHAR(255) NOT NULL,
    grade         INT          NOT NULL,
    gender        INT          NOT NULL,
    type          INT          NOT NULL,
    stage         INT          NOT NULL,
    order_num     INT          NOT NULL,
    create_time   TIMESTAMP    NOT NULL,
    update_time   TIMESTAMP    NOT NULL,

    CONSTRAINT pk_sport_event_id PRIMARY KEY (id),
    CONSTRAINT fk_sport_meet_event_meet_id FOREIGN KEY (sport_meet_id) REFERENCES tbl_sport_meet (id)
);

CREATE INDEX ix_sport_event_sport_meet_id ON tbl_sport_event (sport_meet_id);

COMMENT ON TABLE tbl_sport_event IS '比赛';

COMMENT ON COLUMN tbl_sport_event.id IS '主键Id';
COMMENT ON COLUMN tbl_sport_event.sport_meet_id IS '运动会';
COMMENT ON COLUMN tbl_sport_event.name IS '名称';
COMMENT ON COLUMN tbl_sport_event.grade IS '年级#type:AthleteGrade';
COMMENT ON COLUMN tbl_sport_event.gender IS '性别#type:AthleteGender';
COMMENT ON COLUMN tbl_sport_event.type IS '类型#type:SportEventType';
COMMENT ON COLUMN tbl_sport_event.stage IS '预决赛#type:SportEventStage';
COMMENT ON COLUMN tbl_sport_event.order_num IS '排序号';
COMMENT ON COLUMN tbl_sport_event.create_time IS '创建时间';
COMMENT ON COLUMN tbl_sport_event.update_time IS '更新时间';


/*
-- ---------------------------------------------------------------------------
-- SQLite
-- ---------------------------------------------------------------------------

-- 比赛
CREATE TABLE tbl_sport_event
(
    id            INTEGER NOT NULL, -- 主键Id
    sport_meet_id INTEGER NOT NULL, -- 运动会
    name          TEXT    NOT NULL, -- 名称
    grade         INTEGER NOT NULL, -- 年级#type:AthleteGrade
    gender        INTEGER NOT NULL, -- 性别#type:AthleteGender
    type          INTEGER NOT NULL, -- 类型#type:SportEventType
    stage         INTEGER NOT NULL, -- 预决赛#type:SportEventStage
    order_num     INTEGER NOT NULL, -- 排序号
    create_time   TIMESTAMP     NOT NULL, -- 创建时间
    update_time   TIMESTAMP     NOT NULL, -- 更新时间

    CONSTRAINT pk_sport_event_id PRIMARY KEY (id),
    CONSTRAINT fk_sport_meet_event_meet_id FOREIGN KEY (sport_meet_id) REFERENCES tbl_sport_meet (id)
);

CREATE INDEX ix_sport_event_sport_meet_id ON tbl_sport_event (sport_meet_id);

*/