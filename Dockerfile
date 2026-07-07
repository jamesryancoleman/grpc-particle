FROM golang:1.25-bookworm

LABEL bos.type="driver"
LABEL bos.name="particle.io"
LABEL bos.author="James R. Coleman"
LABEL bos.description="Support for variable reads from particle.io"

RUN mkdir -p /opt/bos/services/common/
COPY drivers/particle/go.mod /opt/bos/services/
COPY drivers/particle/go.sum /opt/bos/services/
COPY common/ /opt/bos/services/common/

WORKDIR /opt/bos/services/common/
RUN go install .

COPY drivers/particle/ /opt/bos/services/drivers/particle/

WORKDIR /opt/bos/services/drivers/particle/cmd/server/

ENV REDIS_ADDR=redis:6379

CMD [ "go","run","server.go"]