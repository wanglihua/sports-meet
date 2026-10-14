CREATE TABLE tbl_warehouse
(
    id          BIGINT       NOT NULL,
    code        VARCHAR(20)  NOT NULL,
    name        VARCHAR(200) NOT NULL,
    description VARCHAR(300) NOT NULL,
    status      INT          NOT NULL,
    create_time TIMESTAMP    NOT NULL,
    update_time TIMESTAMP    NOT NULL,

    CONSTRAINT pk_warehouse_id PRIMARY KEY (id)
);

CREATE UNIQUE INDEX ix_warehouse_name ON tbl_warehouse(name);
CREATE UNIQUE INDEX ix_warehouse_code ON tbl_warehouse(code);

COMMENT ON TABLE tbl_warehouse IS '仓库';

COMMENT ON COLUMN tbl_warehouse.id IS '主键Id';
COMMENT ON COLUMN tbl_warehouse.code IS '编码';
COMMENT ON COLUMN tbl_warehouse.name IS '名称';
COMMENT ON COLUMN tbl_warehouse.description IS '描述';
COMMENT ON COLUMN tbl_warehouse.status IS '状态';
COMMENT ON COLUMN tbl_warehouse.create_time IS '创建时间';
COMMENT ON COLUMN tbl_warehouse.update_time IS '更新时间';
