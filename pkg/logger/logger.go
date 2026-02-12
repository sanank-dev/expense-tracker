package logger


import ( "go.uber.org/zap" )

type Logger struct{
	zap *zap.Logger
}

func New(mode string) (*Logger,error) {
	var l *zap.Logger
	var err error

	if mode == "development"{
		l,err = zap.NewDevelopment()
	} else {

		l,err = zap.NewProduction()
	}


	if err != nil{
		return nil,err
	}
	return &Logger{zap: l},nil
}


func (l *Logger)Info(msg string, fileds...zap.Field)  {
	l.zap.Info(msg,fileds...)
}

func (l *Logger) Error(msg string,fields...zap.Field)  {
	l.zap.Error(msg,fields...)
}

func (l *Logger) Sync() {
	_ = l.zap.Sync()
}