.PHONY: dev build build-worker icon clean

# Wails 开发模式
dev:
	wails dev

# Wails 生产构建
build: icon
	wails build

# Windows worker 子进程构建
build-worker:
	GOOS=windows GOARCH=amd64 go build -o bin/worker.exe ./cmd/worker

# 将 appicon.png 转换为 icon.ico（magick 优先，python+pillow fallback，跨平台）
icon:
	@if command -v magick >/dev/null 2>&1; then \
		magick build/appicon.png -trim +repage -background none -gravity center \
			-extent "%[fx:max(w,h)]x%[fx:max(w,h)]" \
			-define icon:auto-resize=256,128,64,48,32,24,16 build/windows/icon.ico; \
	elif command -v python3 >/dev/null 2>&1 || command -v python >/dev/null 2>&1; then \
		$(if $(shell command -v python3 2>/dev/null),python3,python) -c \
			"from PIL import Image; img=Image.open('build/appicon.png').convert('RGBA'); a=img.getchannel('A'); b=a.getbbox(); img=img.crop(b) if b else img; w,h=img.size; s=max(w,h); c=Image.new('RGBA',(s,s),(0,0,0,0)); c.paste(img,((s-w)//2,(s-h)//2),img); c.save('build/windows/icon.ico',format='ICO',sizes=[(256,256),(128,128),(64,64),(48,48),(32,32),(16,16)])"; \
	else \
		echo "[WARN] Neither magick nor python found. Install ImageMagick or Pillow."; \
	fi

clean:
	rm -rf bin/ frontend/dist/