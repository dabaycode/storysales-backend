package model

import "mime/multipart"

type SingleFile struct {
	File   multipart.File
	Header *multipart.FileHeader
	Error  error
}
