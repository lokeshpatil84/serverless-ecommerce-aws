// cmd/image-processor/main.go
package main

import (
    "bytes"
    "context"
    "fmt"
    "image"
    "image/jpeg"
    "image/png"
    "log"
    "os"
    "strings"

    "github.com/aws/aws-lambda-go/events"
    "github.com/aws/aws-lambda-go/lambda"
    "github.com/aws/aws-sdk-go-v2/aws"
    "github.com/aws/aws-sdk-go-v2/config"
    "github.com/aws/aws-sdk-go-v2/service/s3"
    "github.com/nfnt/resize"
)

var (
    s3Client *s3.Client
    region   string
)

func init() {
    region = os.Getenv("AWS_REGION")
    cfg, err := config.LoadDefaultConfig(context.TODO(), config.WithRegion(region))
    if err != nil {
        log.Fatalf("Unable to load SDK config: %v", err)
    }

    s3Client = s3.NewFromConfig(cfg)
}

func handler(ctx context.Context, s3Event events.S3Event) error {
    for _, record := range s3Event.Records {
        bucket := record.S3.Bucket.Name
        key := record.S3.Object.Key

        // Only process images in the uploads folder
        if !strings.HasPrefix(key, "uploads/") {
            continue
        }

        // Get the image from S3
        input := &s3.GetObjectInput{
            Bucket: aws.String(bucket),
            Key:    aws.String(key),
        }

        result, err := s3Client.GetObject(context.TODO(), input)
        if err != nil {
            return fmt.Errorf("failed to get object: %v", err)
        }
        defer result.Body.Close()

        // Decode image based on file extension
        var img image.Image
        if strings.HasSuffix(key, ".jpg") || strings.HasSuffix(key, ".jpeg") {
            img, err = jpeg.Decode(result.Body)
        } else if strings.HasSuffix(key, ".png") {
            img, err = png.Decode(result.Body)
        } else {
            return fmt.Errorf("unsupported image format: %s", key)
        }

        if err != nil {
            return fmt.Errorf("failed to decode image: %v", err)
        }

        // Resize image
        resizedImg := resize.Resize(800, 0, img, resize.Lanczos3)

        // Create a new key for the resized image
        newKey := strings.Replace(key, "uploads/", "resized/", 1)

        // Upload resized image to S3
        buf := new(bytes.Buffer)
        if strings.HasSuffix(key, ".jpg") || strings.HasSuffix(key, ".jpeg") {
            err = jpeg.Encode(buf, resizedImg, nil)
        } else if strings.HasSuffix(key, ".png") {
            err = png.Encode(buf, resizedImg)
        }

        if err != nil {
            return fmt.Errorf("failed to encode image: %v", err)
        }

        contentType := "image/jpeg"
        if strings.HasSuffix(key, ".png") {
            contentType = "image/png"
        }
        
        putInput := &s3.PutObjectInput{
            Bucket:      aws.String(bucket),
            Key:         aws.String(newKey),
            Body:        bytes.NewReader(buf.Bytes()),
            ContentType: aws.String(contentType),
        }

        _, err = s3Client.PutObject(context.TODO(), putInput)
        if err != nil {
            return fmt.Errorf("failed to upload resized image: %v", err)
        }

        log.Printf("Successfully resized %s and uploaded to %s", key, newKey)
    }

    return nil
}

func main() {
    lambda.Start(handler)
}