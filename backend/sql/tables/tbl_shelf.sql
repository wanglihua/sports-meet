CREATE TABLE tbl_shelf
(
    id           BIGINT       NOT NULL,
    warehouse_id BIGINT       NOT NULL,
    code         VARCHAR(20)  NOT NULL,
    name         VARCHAR(200) NOT NULL,
    description  VARCHAR(300) NOT NULL,
    status       INT          NOT NULL,
    create_time  TIMESTAMP    NOT NULL,
    update_time  TIMESTAMP    NOT NULL,

    CONSTRAINT pk_shelf_id PRIMARY KEY (id),
    CONSTRAINT fk_shelf_warehouse_id FOREIGN KEY (warehouse_id) REFERENCES tbl_warehouse (id)
);

CREATE UNIQUE INDEX ix_shelf_warehouse_code ON tbl_shelf (warehouse_id, code);
CREATE UNIQUE INDEX ix_shelf_warehouse_name ON tbl_shelf (warehouse_id, name);

