# database


### 使用

1. 引入数据库驱动, 在 go 程序中, `_ "github.com/go-sql-driver/mysql"`
2. 注册到脚本域下, `sql.Load(vm)`
3. 脚本域中, 使用如下代码

```
namespace test;

use database\sql\open;

$db = open("mysql", "root:root@/temp");

$db->ping();

$rows = $db->query("SELECT id, age, name, coin, create_at FROM users");

for ;$rows->next(); {
    $rows->scan($id, $age, $name, $coin, $create_at);

    echo "id: {$id}, age: {$age}, name: {$name}, coin: {$coin}, create_at: {$create_at}\n";
}

```