package web

import (
	"fmt"
	"net/http"

	"github.com/18110512616/edgekit/acme"
	"github.com/18110512616/edgekit/config"
	"github.com/18110512616/edgekit/thirdlib/gdylib/stringsp"
	"github.com/gin-gonic/gin"
)

func acmeList(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"ret": 0, "acmelist": config.GetACMEList()})
}

func addACMECert(c *gin.Context) {
	var requestObj config.ACMECert
	if err := c.BindJSON(&requestObj); err != nil {
		c.JSON(http.StatusOK, gin.H{"ret": 1, "msg": "请求解析出错"})
		return
	}
	if err := config.CheckACMECertAvalid(&requestObj); err != nil {
		c.JSON(http.StatusOK, gin.H{"ret": 1, "msg": err.Error()})
		return
	}
	if requestObj.CertKey == "" {
		requestObj.CertKey = stringsp.GetRandomString(16)
	}
	requestObj.Status = "空闲"
	requestObj.StatusMsg = ""
	if err := config.UpdateACMECert(&requestObj); err != nil {
		c.JSON(http.StatusOK, gin.H{"ret": 1, "msg": "证书任务添加出错"})
		return
	}
	if requestObj.Enable && acme.Default() != nil {
		acme.Default().IssueNow(requestObj.CertKey)
	}
	c.JSON(http.StatusOK, gin.H{"ret": 0, "msg": "", "certKey": requestObj.CertKey})
}

func alterACMECert(c *gin.Context) {
	certKey := c.Query("key")
	var requestObj config.ACMECert
	if err := c.BindJSON(&requestObj); err != nil {
		c.JSON(http.StatusOK, gin.H{"ret": 1, "msg": "请求解析出错"})
		return
	}
	if err := config.CheckACMECertAvalid(&requestObj); err != nil {
		c.JSON(http.StatusOK, gin.H{"ret": 1, "msg": err.Error()})
		return
	}
	requestObj.CertKey = certKey
	// 保留后端运行态，避免保存后被清空
	for _, old := range config.GetACMEList() {
		if old.CertKey == certKey {
			requestObj.Status = old.Status
			requestObj.StatusMsg = old.StatusMsg
			requestObj.NotAfter = old.NotAfter
			requestObj.CertFile = old.CertFile
			requestObj.KeyFile = old.KeyFile
			break
		}
	}
	if err := config.UpdateACMECert(&requestObj); err != nil {
		c.JSON(http.StatusOK, gin.H{"ret": 1, "msg": fmt.Sprintf("更新证书任务出错:%s", err.Error())})
		return
	}
	if requestObj.Enable && acme.Default() != nil {
		acme.Default().IssueNow(certKey)
	}
	c.JSON(http.StatusOK, gin.H{"ret": 0, "msg": ""})
}

func deleteACMECert(c *gin.Context) {
	certKey := c.Query("key")
	if err := config.RemoveACMECert(certKey); err != nil {
		c.JSON(http.StatusOK, gin.H{"ret": 1, "msg": fmt.Sprintf("删除证书任务出错:%s", err.Error())})
		return
	}
	c.JSON(http.StatusOK, gin.H{"ret": 0, "msg": ""})
}

func issueACMECert(c *gin.Context) {
	certKey := c.Query("key")
	if acme.Default() == nil {
		c.JSON(http.StatusOK, gin.H{"ret": 1, "msg": "ACME 管理器未初始化"})
		return
	}
	acme.Default().IssueNow(certKey)
	c.JSON(http.StatusOK, gin.H{"ret": 0, "msg": "已触发证书申请"})
}
