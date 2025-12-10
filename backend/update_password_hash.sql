-- SQL更新脚本：更新用户密码哈希值
-- 此脚本用于将admin和demo用户的密码哈希更新为正确的值
-- 密码：admin123

-- 更新admin用户的密码哈希
UPDATE users 
SET password_hash = '$2a$10$Yigd7HtEmIcdd7ByK5NmDOjHwsN3l4PaHdmcx4s.8s7n.uAAZbyJm'
WHERE username = 'admin';

-- 更新demo用户的密码哈希
UPDATE users 
SET password_hash = '$2a$10$Yigd7HtEmIcdd7ByK5NmDOjHwsN3l4PaHdmcx4s.8s7n.uAAZbyJm'
WHERE username = 'demo';

-- 验证更新结果
SELECT username, role, status 
FROM users 
WHERE username IN ('admin', 'demo');