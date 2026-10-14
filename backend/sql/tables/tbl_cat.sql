CREATE TABLE tbl_cat
(
    id          BIGINT         NOT NULL,
    name        VARCHAR(127)   NOT NULL,
    amount      decimal(18, 2) not null,
    male        bool           not null,
    create_time TIMESTAMP      NOT NULL,
    update_time TIMESTAMP      NOT NULL,

    CONSTRAINT pk_cat_id PRIMARY KEY (id)
);

COMMENT ON TABLE tbl_cat IS '猫';

COMMENT ON COLUMN tbl_cat.id IS '主键id';
COMMENT ON COLUMN tbl_cat.name IS '名字';
COMMENT ON COLUMN tbl_cat.amount IS '金额';
COMMENT ON COLUMN tbl_cat.male IS '是不是雄的';
COMMENT ON COLUMN tbl_cat.create_time IS '创建时间';
COMMENT ON COLUMN tbl_cat.update_time IS '更新时间';

