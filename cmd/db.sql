CREATE TABLE `x_admin_log` (
  `auto_id` bigint(20) NOT NULL /*T![auto_rand] AUTO_RANDOM(5) */ COMMENT '自增 id',
  `id` bigint(20) DEFAULT '0' COMMENT 'id',
  `user_id` int(11) DEFAULT '0' COMMENT ' 管理员 id',
  `merchant_id` int(11) DEFAULT '0' COMMENT ' 商户 id',
  `account` varchar(32) COLLATE utf8mb4_general_ci DEFAULT NULL COMMENT ' 账号',
  `req_path` varchar(255) COLLATE utf8mb4_general_ci DEFAULT NULL COMMENT '请求路径',
  `req_data` json DEFAULT NULL COMMENT '请求参数',
  `ip` varchar(64) COLLATE utf8mb4_general_ci DEFAULT NULL COMMENT '请求 ip',
  `create_time` datetime(3) DEFAULT CURRENT_TIMESTAMP(3) COMMENT ' 创建时间',
  PRIMARY KEY (`auto_id`) /*T![clustered_index] CLUSTERED */,
  UNIQUE KEY `idx_id` (`id`),
  KEY `idx_create_time_id` (`create_time`,`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;

CREATE TABLE `x_admin_role` (
  `auto_id` bigint(20) NOT NULL /*T![auto_rand] AUTO_RANDOM(5) */ COMMENT '自增 id',
  `id` bigint(20) DEFAULT '0' COMMENT 'id',
  `state` int(11) DEFAULT '1' COMMENT '状态(1:启用，2:封禁)',
  `merchant_id` int(11) DEFAULT '0' COMMENT '商户id,总后台商户id为空',
  `role_name` varchar(32) COLLATE utf8mb4_general_ci DEFAULT '' COMMENT '角色名称',
  `parent_id` int(11) DEFAULT '0' COMMENT '上级角色 id',
  `parent` varchar(32) COLLATE utf8mb4_general_ci DEFAULT '' COMMENT '上级角色',
  `role_data` json DEFAULT NULL COMMENT '角色权限',
  `memo` varchar(255) COLLATE utf8mb4_general_ci DEFAULT NULL COMMENT '备注',
  `create_time` datetime(3) DEFAULT CURRENT_TIMESTAMP(3),
  PRIMARY KEY (`auto_id`) /*T![clustered_index] CLUSTERED */,
  UNIQUE KEY `idx_id` (`id`),
  UNIQUE KEY `idx_merchant_role` (`merchant_id`,`role_name`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;

CREATE TABLE `x_admin_user` (
  `auto_id` bigint(20) NOT NULL /*T![auto_rand] AUTO_RANDOM(5) */ COMMENT '自增 id',
  `id` bigint(20) DEFAULT '0' COMMENT 'id',
  `merchant_id` int(11) DEFAULT '0' COMMENT '商户id,总后台商户id为空',
  `account` varchar(32) COLLATE utf8mb4_general_ci DEFAULT '' COMMENT '账号',
  `password` varchar(1024) COLLATE utf8mb4_general_ci DEFAULT '' COMMENT '密码',
  `role_name` varchar(32) COLLATE utf8mb4_general_ci DEFAULT '' COMMENT '角色',
  `role_id` int(11) DEFAULT '0' COMMENT '角色 Id',
  `state` int(11) DEFAULT '1' COMMENT '状态 1启用,2禁用',
  `memo` varchar(255) COLLATE utf8mb4_general_ci DEFAULT '' COMMENT '备注',
  `verify_secret` varchar(64) COLLATE utf8mb4_general_ci DEFAULT '' COMMENT '操作谷歌验证码',
  `login_count` int(11) DEFAULT '0' COMMENT '登录次数',
  `login_ip` varchar(64) COLLATE utf8mb4_general_ci DEFAULT '' COMMENT '登录ip',
  `login_time` datetime(3) DEFAULT CURRENT_TIMESTAMP(3) COMMENT '登录时间',
  `create_time` datetime(3) DEFAULT CURRENT_TIMESTAMP(3) COMMENT '创建时间',
  PRIMARY KEY (`auto_id`) /*T![clustered_index] CLUSTERED */,
  UNIQUE KEY `idx_id` (`id`),
  UNIQUE KEY `idx_account` (`account`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;

CREATE TABLE `x_merchant` (
  `auto_id` bigint(20) NOT NULL /*T![auto_rand] AUTO_RANDOM(5) */ COMMENT '自增 id',
  `id` int(11) DEFAULT '0' COMMENT 'id',
  `name` varchar(255) COLLATE utf8mb4_general_ci DEFAULT '' COMMENT '商户名称',
  `state` int(11) DEFAULT '1' COMMENT '状态 1启用,2禁用',
  `memo` varchar(255) COLLATE utf8mb4_general_ci DEFAULT '' COMMENT '备注',
  `create_time` datetime(3) DEFAULT CURRENT_TIMESTAMP(3) COMMENT '创建时间',
  PRIMARY KEY (`auto_id`) /*T![clustered_index] CLUSTERED */,
  UNIQUE KEY `idx_id` (`id`),
  UNIQUE KEY `idx_name` (`name`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;

