package driver

import (
	"github.com/php-any/origami/data"
)

func Load(vm data.VM) {
	// 添加类
	vm.AddClass(NewConnClass())
	vm.AddClass(NewDriverClass())
	vm.AddClass(NewResultClass())
	vm.AddClass(NewRowsClass())
	vm.AddClass(NewStmtClass())
	vm.AddClass(NewTxClass())
}
