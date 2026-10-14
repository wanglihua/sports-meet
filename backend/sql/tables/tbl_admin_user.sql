CREATE TABLE tbl_admin_user
(
    id          BIGINT    NOT NULL,
    user_id     BIGINT    NOT NULL,
    create_time TIMESTAMP NOT NULL,

    CONSTRAINT pk_system_admin_user_id PRIMARY KEY (id),
    CONSTRAINT fk_system_admin_user_user_id FOREIGN KEY (user_id) REFERENCES tbl_user (id)
);

CREATE UNIQUE INDEX ix_system_admin_user_user_id ON tbl_admin_user (user_id);

COMMENT ON TABLE tbl_admin_user IS '系统管理员';

COMMENT ON COLUMN tbl_admin_user.id IS '主键id';
COMMENT ON COLUMN tbl_admin_user.user_id IS '系统用户';
COMMENT ON COLUMN tbl_admin_user.create_time IS '创建时间';

INSERT INTO tbl_admin_user(id, user_id, create_time)
VALUES (1, 1, '2025-01-01');