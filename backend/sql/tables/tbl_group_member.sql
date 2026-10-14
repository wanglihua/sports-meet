CREATE TABLE tbl_group_member
(
    id          BIGINT    NOT NULL,
    group_id    BIGINT    NOT NULL,
    user_id     BIGINT    NOT NULL,
    create_time TIMESTAMP NOT NULL,

    CONSTRAINT pk_group_member_id PRIMARY KEY (id),
    CONSTRAINT fk_group_member_group_id FOREIGN KEY (group_id) REFERENCES tbl_group (id),
    CONSTRAINT fk_group_member_user_id FOREIGN KEY (user_id) REFERENCES tbl_user (id)
);

CREATE UNIQUE INDEX ix_group_member_gu ON tbl_group_member (group_id, user_id);

COMMENT ON TABLE tbl_group_member IS '群组成员';
COMMENT ON COLUMN tbl_group_member.id IS 'id';
COMMENT ON COLUMN tbl_group_member.group_id IS '群组';
COMMENT ON COLUMN tbl_group_member.user_id IS '用户';
COMMENT ON COLUMN tbl_group_member.create_time IS '创建时间';
