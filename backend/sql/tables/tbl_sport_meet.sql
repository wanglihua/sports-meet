CREATE TABLE tbl_sport_meet
(
    id          BIGINT       NOT NULL,
    name        VARCHAR(255) NOT NULL,
    current     BOOLEAN      NOT NULL,
    create_time TIMESTAMP    NOT NULL,
    update_time TIMESTAMP    NOT NULL,

    CONSTRAINT pk_sport_meet_id PRIMARY KEY (id)
);

COMMENT ON TABLE tbl_sport_meet IS '运动会';

COMMENT ON COLUMN tbl_sport_meet.id IS '主键Id';
COMMENT ON COLUMN tbl_sport_meet.name IS '名称';
COMMENT ON COLUMN tbl_sport_meet.current IS '当前举行';
COMMENT ON COLUMN tbl_sport_meet.create_time IS '创建时间';
COMMENT ON COLUMN tbl_sport_meet.update_time IS '更新时间';

/*

-- 运动会
CREATE TABLE tbl_sport_meet
(
    id          INTEGER NOT NULL, -- 主键Id
    name        TEXT    NOT NULL, -- 名称
    "current"   INTEGER NOT NULL, -- 当前举行(0:否, 1:是)
    create_time TIMESTAMP     NOT NULL, -- 创建时间
    update_time TIMESTAMP     NOT NULL, -- 更新时间

    CONSTRAINT pk_sport_meet_id PRIMARY KEY (id)
);

 */