CREATE TABLE tbl_user
(
    id              BIGINT       NOT NULL,
    login_name      VARCHAR(127) NOT NULL,
    user_name       VARCHAR(127) NOT NULL,
    password        VARCHAR(127) NOT NULL,
    salt            VARCHAR(127) NOT NULL,
    last_login_time TIMESTAMP    NOT NULL,
    status          INT          NOT NULL,
    create_time     TIMESTAMP    NOT NULL,
    update_time     TIMESTAMP    NOT NULL,

    CONSTRAINT pk_user_id PRIMARY KEY (id)
);

CREATE UNIQUE INDEX ix_user_login_name ON tbl_user (login_name);

COMMENT ON TABLE tbl_user IS '用户';

COMMENT ON COLUMN tbl_user.id IS '主键id';
COMMENT ON COLUMN tbl_user.login_name IS '登录名';
COMMENT ON COLUMN tbl_user.user_name IS '用户名';
COMMENT ON COLUMN tbl_user.password IS '密码';
COMMENT ON COLUMN tbl_user.salt IS '盐';
COMMENT ON COLUMN tbl_user.last_login_time IS '最近登录';
COMMENT ON COLUMN tbl_user.status IS '状态#type:UserStatus';
COMMENT ON COLUMN tbl_user.create_time IS '创建时间';
COMMENT ON COLUMN tbl_user.update_time IS '更新时间';

-- 密码 111111
INSERT INTO tbl_user(id, login_name, user_name, password, salt, last_login_time, status, create_time, update_time)
VALUES (1, 'admin', '管理员', 'f82f9bfc136b2761b8ad4973997381849eb9eda510550f94d2974b471d8ce16f', 'great_xyz_salt', '2001-01-01', 100, '2001-01-01', '2025-01-01');