ikuaipasser Linux amd64 安装包

安装：
  tar -xzf ikuaipasser-linux-amd64.tar.gz
  cd ikuaipasser-linux-amd64
  sudo sh install.sh

默认地址：
  http://服务器IP:18080

默认管理员账号：
  admin / admin

运行目录：
  /opt/ikuaipasser

服务管理：
  systemctl status ikuaipasser
  systemctl restart ikuaipasser
  journalctl -u ikuaipasser -f

升级说明：
  再次执行 install.sh 会覆盖程序和前端静态文件，但不会删除
  /opt/ikuaipasser/config.yaml 和 /opt/ikuaipasser/data。
