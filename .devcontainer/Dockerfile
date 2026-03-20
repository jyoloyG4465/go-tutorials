FROM golang:1.22

# 作業ディレクトリ
WORKDIR /workspaces

# 必要ならツール追加
RUN apt-get update && apt-get install -y git

# Goのパス設定（任意）
ENV GOPATH=/go
ENV PATH=$GOPATH/bin:$PATH