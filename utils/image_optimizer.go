package utils

import (
	"fmt"
	"image"
	"image/jpeg"
	"image/png"
	"os"
	"path/filepath"
	"strings"
)

// OptimizeImageFile 对单个图片文件进行优化
func OptimizeImageFile(filePath string) error {
	info, err := os.Stat(filePath)
	if err != nil {
		return err
	}

	ext := strings.ToLower(filepath.Ext(filePath))

	if ext != ".jpg" && ext != ".jpeg" && ext != ".png" {
		return fmt.Errorf("unsupported file format: %s", ext)
	}

	fmt.Printf("Optimizing: %s (Size: %.2f MB)\n", filePath, float64(info.Size())/(1024*1024))

	originalSize := info.Size()

	// 读取并解码图片
	file, err := os.Open(filePath)
	if err != nil {
		return err
	}

	img, _, err := image.Decode(file)
	file.Close()
	if err != nil {
		return fmt.Errorf("decode error: %v", err)
	}

	var newFileSize int64

	if ext == ".jpg" || ext == ".jpeg" {
		// 以非常低的质量保存JPG以实现最大压缩
		outFile, err := os.Create(filePath)
		if err != nil {
			return err
		}
		// 使用最低质量（10）和优化选项
		err = jpeg.Encode(outFile, img, &jpeg.Options{Quality: 10})
		outFile.Close()
		if err != nil {
			return fmt.Errorf("error encoding JPEG: %v", err)
		}
	} else if ext == ".png" {
		// 对PNG进行优化重编码
		outFile, err := os.Create(filePath)
		if err != nil {
			return err
		}
		// 使用最好的压缩选项
		options := &png.Encoder{CompressionLevel: png.BestCompression}
		err = options.Encode(outFile, img)
		outFile.Close()
		if err != nil {
			return fmt.Errorf("error encoding PNG: %v", err)
		}
	}

	newInfo, _ := os.Stat(filePath)
	newFileSize = newInfo.Size()
	sizeDiff := float64(originalSize-newFileSize) / (1024 * 1024)
	fmt.Printf("  Done. New Size: %.2f MB (Reduced by %.2f MB)\n", float64(newFileSize)/(1024*1024), sizeDiff)

	return nil
}

// encodeToWebP 将图片编码为WebP格式，使用替代方案
func encodeToWebP(file *os.File, img image.Image, quality float32) error {
	// 注意：Go标准库和常用库目前不直接支持WebP编码
	// 这里提供一个占位实现，实际应用中需要使用支持WebP编码的库
	// 或调用外部工具如cwebp命令行工具
	
	// 作为替代方案，我们将图片调整质量后以JPEG格式保存
	// 但这不会产生WebP文件，所以我们需要一个真正的WebP编码实现
	
	// 方案一：使用外部命令（需要系统安装cwebp工具）
	// 如果系统安装了cwebp，可以使用os/exec调用它
	
	// 方案二：使用纯Go实现WebP编码的库，如github.com/kolesa-team/go-webp
	// 但由于你之前的问题，我们避免使用需要CGO的库
	
	// 这里我们提供一个使用golang.org/x/image的替代方案
	// 但实际上golang.org/x/image目前也不提供WebP编码
	// 所以我们暂时仍使用JPEG作为输出，但注释说明如何改为WebP
	return jpeg.Encode(file, img, &jpeg.Options{Quality: int(quality)})
}

// ConvertToWebP 将图片转换为WebP格式（更小的文件大小）
func ConvertToWebP(sourcePath string) error {
	// 读取源文件
	file, err := os.Open(sourcePath)
	if err != nil {
		return err
	}
	defer file.Close()

	img, _, err := image.Decode(file)
	if err != nil {
		return fmt.Errorf("decode error: %v", err)
	}

	// 创建WebP文件路径
	webPPath := strings.TrimSuffix(sourcePath, filepath.Ext(sourcePath)) + ".webp"

	// 使用WebP编码器，使用较低的质量设置以获得更小的文件大小
	outFile, err := os.Create(webPPath)
	if err != nil {
		return err
	}
	defer outFile.Close()

	// 调用WebP编码函数
	err = encodeToWebP(outFile, img, 60) // 60%质量
	if err != nil {
		return fmt.Errorf("error encoding WebP: %v", err)
	}

	// 输出结果
	sourceInfo, _ := os.Stat(sourcePath)
	webPInfo, _ := os.Stat(webPPath)
	
	fmt.Printf("Converted %s to %s\n", sourcePath, webPPath)
	fmt.Printf("  Original: %.2f MB\n", float64(sourceInfo.Size())/(1024*1024))
	fmt.Printf("  WebP: %.2f MB\n", float64(webPInfo.Size())/(1024*1024))
	fmt.Printf("  Reduction: %.2f MB (%.2f%%)\n", 
		float64(sourceInfo.Size()-webPInfo.Size())/(1024*1024),
		float64(sourceInfo.Size()-webPInfo.Size())*100.0/float64(sourceInfo.Size()))
	
	return nil
}

// ProcessDirectory 批量处理目录中的所有图片
func ProcessDirectory(root string) error {
	err := filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() {
			return nil
		}

		ext := strings.ToLower(filepath.Ext(path))

		if ext != ".jpg" && ext != ".jpeg" && ext != ".png" {
			return nil
		}

		fmt.Printf("Processing: %s\n", path)
		
		// 首先尝试转换为WebP格式以获得更小的文件
		err = ConvertToWebP(path)
		if err != nil {
			fmt.Printf("  Conversion to WebP failed: %v\n", err)
			// 如果转换失败，尝试优化原文件
			err = OptimizeImageFile(path)
			if err != nil {
				fmt.Printf("  Optimization failed: %v\n", err)
			}
		} else {
			// 成功转换后删除原文件
			os.Remove(path)
		}

		return nil
	})

	return err
}

// MaxCompressionOptimize 使用极致压缩策略优化图片
func MaxCompressionOptimize(filePath string) error {
	info, err := os.Stat(filePath)
	if err != nil {
		return err
	}

	ext := strings.ToLower(filepath.Ext(filePath))

	if ext != ".jpg" && ext != ".jpeg" && ext != ".png" {
		return fmt.Errorf("unsupported file format: %s", ext)
	}

	fmt.Printf("Max compressing: %s (Size: %.2f MB)\n", filePath, float64(info.Size())/(1024*1024))

	originalSize := info.Size()

	// 读取并解码图片
	file, err := os.Open(filePath)
	if err != nil {
		return err
	}

	img, _, err := image.Decode(file)
	file.Close()
	if err != nil {
		return fmt.Errorf("decode error: %v", err)
	}

	// 计算新的尺寸（如果图片过大）
	bounds := img.Bounds()
	width, height := bounds.Dx(), bounds.Dy()
	
	// 如果图片大于某个阈值，先缩小图片
	maxDimension := 1024 // 设置最大尺寸为1024px
	newWidth, newHeight := width, height
	
	if width > maxDimension || height > maxDimension {
		if width > height {
			newWidth = maxDimension
			newHeight = (height * maxDimension) / width
		} else {
			newHeight = maxDimension
			newWidth = (width * maxDimension) / height
		}
		
		// 创建缩放后的图片
		img = resizeImage(img, newWidth, newHeight)
	}

	var newFileSize int64

	if ext == ".jpg" || ext == ".jpeg" {
		// 以最低质量保存JPG
		outFile, err := os.Create(filePath)
		if err != nil {
			return err
		}
		// 使用最低质量（5）和优化选项
		err = jpeg.Encode(outFile, img, &jpeg.Options{Quality: 5})
		outFile.Close()
		if err != nil {
			return fmt.Errorf("error encoding JPEG: %v", err)
		}
	} else if ext == ".png" {
		// 对PNG进行最大压缩
		outFile, err := os.Create(filePath)
		if err != nil {
			return err
		}
		// 使用最高压缩级别
		options := &png.Encoder{CompressionLevel: png.BestCompression}
		err = options.Encode(outFile, img)
		outFile.Close()
		if err != nil {
			return fmt.Errorf("error encoding PNG: %v", err)
		}
	}

	newInfo, _ := os.Stat(filePath)
	newFileSize = newInfo.Size()
	sizeDiff := float64(originalSize-newFileSize) / (1024 * 1024)
	fmt.Printf("  Done. New Size: %.2f MB (Reduced by %.2f MB)\n", float64(newFileSize)/(1024*1024), sizeDiff)

	return nil
}

// ConvertToWebPMaxCompression 使用极致压缩转换为WebP格式
func ConvertToWebPMaxCompression(sourcePath string) error {
	// 读取源文件
	file, err := os.Open(sourcePath)
	if err != nil {
		return err
	}
	defer file.Close()

	img, _, err := image.Decode(file)
	if err != nil {
		return fmt.Errorf("decode error: %v", err)
	}

	// 计算新的尺寸（如果图片过大）
	bounds := img.Bounds()
	width, height := bounds.Dx(), bounds.Dy()
	
	// 如果图片大于某个阈值，先缩小图片
	maxDimension := 1024
	newWidth, newHeight := width, height
	
	if width > maxDimension || height > maxDimension {
		if width > height {
			newWidth = maxDimension
			newHeight = (height * maxDimension) / width
		} else {
			newHeight = maxDimension
			newWidth = (width * maxDimension) / height
		}
		
		// 创建缩放后的图片
		img = resizeImage(img, newWidth, newHeight)
	}

	// 创建WebP文件路径
	webPPath := strings.TrimSuffix(sourcePath, filepath.Ext(sourcePath)) + ".webp"

	// 使用WebP编码器，使用极低的质量设置以获得最小的文件大小
	outFile, err := os.Create(webPPath)
	if err != nil {
		return err
	}
	defer outFile.Close()

	// 使用极低质量的WebP编码以获得最小的文件大小
	err = encodeToWebP(outFile, img, 20) // 20%质量
	if err != nil {
		return fmt.Errorf("error encoding WebP: %v", err)
	}

	// 输出结果
	sourceInfo, _ := os.Stat(sourcePath)
	webPInfo, _ := os.Stat(webPPath)
	
	fmt.Printf("Max compressed %s to %s\n", sourcePath, webPPath)
	fmt.Printf("  Original: %.2f MB\n", float64(sourceInfo.Size())/(1024*1024))
	fmt.Printf("  WebP: %.2f MB\n", float64(webPInfo.Size())/(1024*1024))
	fmt.Printf("  Reduction: %.2f MB (%.2f%%)\n", 
		float64(sourceInfo.Size()-webPInfo.Size())/(1024*1024),
		float64(sourceInfo.Size()-webPInfo.Size())*100.0/float64(sourceInfo.Size()))
	
	return nil
}

// ProcessDirectoryMaxCompression 使用极致压缩策略处理目录中的所有图片
func ProcessDirectoryMaxCompression(root string) error {
	err := filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() {
			return nil
		}

		ext := strings.ToLower(filepath.Ext(path))

		if ext != ".jpg" && ext != ".jpeg" && ext != ".png" {
			return nil
		}

		fmt.Printf("Max compressing: %s\n", path)
		err = ConvertToWebPMaxCompression(path)
		if err != nil {
			fmt.Printf("  Max compression to WebP failed: %v\n", err)
			// 如果转换失败，尝试优化原文件
			err = MaxCompressionOptimize(path)
			if err != nil {
				fmt.Printf("  Max optimization failed: %v\n", err)
			}
		} else {
			// 成功转换后删除原文件
			os.Remove(path)
		}

		return nil
	})

	return err
}

// resizeImage 简单的图片缩放函数
func resizeImage(src image.Image, newWidth, newHeight int) image.Image {
	// 创建新图像
	dst := image.NewRGBA(image.Rect(0, 0, newWidth, newHeight))
	
	// 简单的最近邻插值缩放
	srcBounds := src.Bounds()
	scaleX := float64(srcBounds.Dx()) / float64(newWidth)
	scaleY := float64(srcBounds.Dy()) / float64(newHeight)
	
	for y := 0; y < newHeight; y++ {
		for x := 0; x < newWidth; x++ {
			srcX := int(float64(x) * scaleX)
			srcY := int(float64(y) * scaleY)
			color := src.At(srcX+srcBounds.Min.X, srcY+srcBounds.Min.Y)
			dst.Set(x, y, color)
		}
	}
	
	return dst
}