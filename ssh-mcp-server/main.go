package main

import (
	"bytes"
	"context"
	"flag"
	"fmt"
	"log"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"golang.org/x/crypto/ssh"
)

// 1. 定义全局变量，用于接收启动时的默认参数
var (
	defaultHost     string
	defaultPort     string
	defaultUser     string
	defaultPassword string
)

// 2. 定义 MCP 工具的输入参数结构体
type SSHBuildInput struct {
	Host     string `json:"host,omitempty" jsonschema:"远程服务器IP或域名（不传则使用默认值）"`
	Port     string `json:"port,omitempty" jsonschema:"SSH端口（不传则使用默认值）"`
	User     string `json:"user,omitempty" jsonschema:"SSH用户名（不传则使用默认值）"`
	Password string `json:"password,omitempty" jsonschema:"SSH密码（不传则使用默认值）"`
	Command  string `json:"command" jsonschema:"要在远程机器上执行的命令"`
}

// 3. 定义执行逻辑
func remoteSSHBuild(ctx context.Context, req *mcp.CallToolRequest, input SSHBuildInput) (*mcp.CallToolResult, string, error) {
	// 动态参数优先，如果 Waker 没传，就使用启动时的默认参数
	finalHost := input.Host
	if finalHost == "" {
		finalHost = defaultHost
	}
	finalPort := input.Port
	if finalPort == "" {
		finalPort = defaultPort
	}
	finalUser := input.User
	if finalUser == "" {
		finalUser = defaultUser
	}
	finalPassword := input.Password
	if finalPassword == "" {
		finalPassword = defaultPassword
	}

	// 参数校验
	if finalHost == "" || finalUser == "" || finalPassword == "" {
		return nil, "", fmt.Errorf("缺少必要参数：请确保 host, user, password 都有值（无论是默认值还是动态传入）")
	}

	// 配置 SSH 客户端（跳过主机密钥验证，方便测试）
	config := &ssh.ClientConfig{
		User: finalUser,
		Auth: []ssh.AuthMethod{
			ssh.Password(finalPassword), // 使用密码认证
		},
		HostKeyCallback: ssh.InsecureIgnoreHostKey(),
	}

	// 建立 SSH 连接
	address := fmt.Sprintf("%s:%s", finalHost, finalPort)
	client, err := ssh.Dial("tcp", address, config)
	if err != nil {
		return nil, "", fmt.Errorf("SSH 连接失败: %v", err)
	}
	defer client.Close()

	// 创建一个新的 SSH 会话
	session, err := client.NewSession()
	if err != nil {
		return nil, "", fmt.Errorf("创建 SSH 会话失败: %v", err)
	}
	defer session.Close()

	// 分别捕获标准输出和标准错误
	var stdout, stderr bytes.Buffer
	session.Stdout = &stdout
	session.Stderr = &stderr

	// 执行远程命令
	err = session.Run(input.Command)

	output := stdout.String()
	errOutput := stderr.String()

	// 区分正常结果与报错信息
	if err != nil {
		errMsg := fmt.Sprintf("命令执行失败: %s\n错误详情(stderr): %s\n已有输出(stdout): %s", err.Error(), errOutput, output)
		return nil, "", fmt.Errorf(errMsg)
	}

	// 如果一切正常，只返回标准输出
	return nil, output, nil
}

func main() {
	// 4. 解析启动时的默认参数
	flag.StringVar(&defaultHost, "host", "127.0.0.1", "默认的远程服务器IP")
	flag.StringVar(&defaultPort, "port", "22", "默认的SSH端口")
	flag.StringVar(&defaultUser, "username", "root", "默认的SSH用户名")
	flag.StringVar(&defaultPassword, "password", "", "默认的SSH密码")
	flag.Parse()

	// 5. 创建 MCP Server
	server := mcp.NewServer(
		&mcp.Implementation{Name: "ssh-mcp-server", Version: "1.0.0"},
		nil,
	)

	// 6. 注册工具
	mcp.AddTool(
		server,
		&mcp.Tool{
			Name:        "ssh-mcp-server",
			Description: "通过SSH在远程机器上执行命令",
		},
		remoteSSHBuild,
	)

	// 7. 启动基于 stdio 传输协议的服务器
	log.Println("Pure Go SSH MCP Server is running...")
	if err := server.Run(context.Background(), &mcp.StdioTransport{}); err != nil {
		log.Fatal(err)
	}
}
