package sshserver

import (
	"net"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"golang.org/x/crypto/ssh"
	clientFake "k8s.io/client-go/kubernetes/fake"
)

func TestSFTPSubsystemIsRejected(t *testing.T) {
	privateKey, err := generatePrivateKey()
	require.NoError(t, err)
	signer, err := ssh.ParsePrivateKey(privateKey)
	require.NoError(t, err)

	serverConfig := &ssh.ServerConfig{NoClientAuth: true}
	serverConfig.AddHostKey(signer)
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	t.Cleanup(func() { _ = listener.Close() })

	clientset := clientFake.NewSimpleClientset()
	done := make(chan error, 1)
	go func() {
		conn, err := listener.Accept()
		if err != nil {
			done <- err
			return
		}
		server, channels, requests, err := ssh.NewServerConn(conn, serverConfig)
		if err != nil {
			_ = conn.Close()
			done <- err
			return
		}
		defer func() { _ = server.Close() }()
		go ssh.DiscardRequests(requests)
		for incoming := range channels {
			channel, requests, err := incoming.Accept()
			if err != nil {
				done <- err
				return
			}
			handleSSHRequests(clientset, nil, nil, nil, channel, requests, "testuser")
			_ = channel.Close()
		}
		done <- nil
	}()

	client, err := ssh.Dial("tcp", listener.Addr().String(), &ssh.ClientConfig{
		User:            "testuser",
		HostKeyCallback: ssh.FixedHostKey(signer.PublicKey()),
		Timeout:         5 * time.Second,
	})
	require.NoError(t, err)
	t.Cleanup(func() { _ = client.Close() })
	session, err := client.NewSession()
	require.NoError(t, err)
	require.Error(t, session.RequestSubsystem("sftp"), "experimental SFTP must remain unavailable")
	require.Empty(t, clientset.Actions(), "rejecting SFTP must not access Kubernetes")
	_ = session.Close()
	require.NoError(t, client.Close())
	select {
	case err := <-done:
		require.NoError(t, err)
	case <-time.After(5 * time.Second):
		t.Fatal("SSH handler did not exit after client close")
	}
}
