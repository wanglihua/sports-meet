CREATE TABLE tbl_user_login_log
(
    id          BIGINT       NOT NULL,
    user_id     BIGINT       NOT NULL,

    ip_address  VARCHAR(128) NOT NULL,
    user_agent  VARCHAR(300) NOT NULL,

    create_time TIMESTAMP    NOT NULL,

    CONSTRAINT pk_user_login_log_id PRIMARY KEY (id),
    CONSTRAINT fk_user_login_log_user_id FOREIGN KEY (user_id) REFERENCES tbl_user (id)
);

COMMENT ON TABLE tbl_user_login_log IS '用户登录日志';

COMMENT ON COLUMN tbl_user_login_log.id IS '主键id';
COMMENT ON COLUMN tbl_user_login_log.user_id IS '用户';
COMMENT ON COLUMN tbl_user_login_log.ip_address IS 'IP地址';
COMMENT ON COLUMN tbl_user_login_log.user_agent IS '用户代理';
COMMENT ON COLUMN tbl_user_login_log.create_time IS '登录时间';