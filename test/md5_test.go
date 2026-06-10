package test

import (
	"cloud_disk/core/helper"
	"fmt"
	"testing"
)

func TestMd5(t *testing.T) {
	re := helper.GetMd5("1213")
	fmt.Println(re)
}
