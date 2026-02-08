package generator

import (
	"fmt"
	"path/filepath"
	"strings"
)

// generateService 生成单个微服务项目
func (g *Generator) generateService() error {
	data := g.templateData()
	baseDir := g.opts.ProjectName

	fmt.Println("创建微服务项目...")

	// 创建主项目
	if err := g.createServiceModule(baseDir, data); err != nil {
		return err
	}

	// 创建 API 模块
	apiDir := baseDir + "-api"
	if err := g.createApiModule(apiDir, data); err != nil {
		return err
	}

	// 创建 README
	readme := fmt.Sprintf(`# %s

基于 Nebula 框架的微服务项目。

## 模块说明

- **%s**: 服务实现
- **%s-api**: RPC 接口定义

## 快速开始

### 编译

`+"```bash"+`
mvn clean package -DskipTests
`+"```"+`

### 运行

`+"```bash"+`
java -jar %s/target/%s-%s.jar
`+"```"+`

## 配置

参见 %s/src/main/resources/application.yml
`, data.ProjectName, data.ProjectName, data.ProjectName,
		data.ProjectName, data.ProjectName, data.Version,
		data.ProjectName)

	if err := writeFile(filepath.Join(baseDir, "README.md"), readme); err != nil {
		return err
	}

	return nil
}

// createServiceModule 创建服务模块
func (g *Generator) createServiceModule(dir string, data TemplateData) error {
	// 目录结构
	srcDir := filepath.Join(dir, "src/main/java", data.PackagePath)
	resDir := filepath.Join(dir, "src/main/resources")

	if err := mkdir(srcDir); err != nil {
		return err
	}
	if err := mkdir(filepath.Join(srcDir, "controller")); err != nil {
		return err
	}
	if err := mkdir(filepath.Join(srcDir, "service")); err != nil {
		return err
	}
	if err := mkdir(filepath.Join(srcDir, "rpc")); err != nil {
		return err
	}
	if err := mkdir(resDir); err != nil {
		return err
	}

	// pom.xml
	pomContent := fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8"?>
<project xmlns="http://maven.apache.org/POM/4.0.0"
         xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance"
         xsi:schemaLocation="http://maven.apache.org/POM/4.0.0
         http://maven.apache.org/xsd/maven-4.0.0.xsd">
    <modelVersion>4.0.0</modelVersion>

    <parent>
        <groupId>org.springframework.boot</groupId>
        <artifactId>spring-boot-starter-parent</artifactId>
        <version>3.5.8</version>
        <relativePath/>
    </parent>

    <groupId>%s</groupId>
    <artifactId>%s</artifactId>
    <version>%s</version>
    <packaging>jar</packaging>
    <name>%s</name>

    <properties>
        <java.version>21</java.version>
        <nebula.version>%s</nebula.version>
    </properties>

    <dependencies>
        <!-- API 模块 -->
        <dependency>
            <groupId>%s</groupId>
            <artifactId>%s-api</artifactId>
            <version>${project.version}</version>
        </dependency>

        <!-- Nebula Starter Service -->
        <dependency>
            <groupId>io.nebula</groupId>
            <artifactId>nebula-starter-service</artifactId>
            <version>${nebula.version}</version>
        </dependency>

        <!-- Spring Boot Web -->
        <dependency>
            <groupId>org.springframework.boot</groupId>
            <artifactId>spring-boot-starter-web</artifactId>
        </dependency>

        <!-- Spring Boot Actuator -->
        <dependency>
            <groupId>org.springframework.boot</groupId>
            <artifactId>spring-boot-starter-actuator</artifactId>
        </dependency>

        <!-- Lombok -->
        <dependency>
            <groupId>org.projectlombok</groupId>
            <artifactId>lombok</artifactId>
            <optional>true</optional>
        </dependency>

        <!-- Test -->
        <dependency>
            <groupId>org.springframework.boot</groupId>
            <artifactId>spring-boot-starter-test</artifactId>
            <scope>test</scope>
        </dependency>
    </dependencies>

    <build>
        <plugins>
            <plugin>
                <groupId>org.springframework.boot</groupId>
                <artifactId>spring-boot-maven-plugin</artifactId>
            </plugin>
        </plugins>
    </build>
</project>
`, data.GroupID, data.ArtifactID, data.Version, data.ProjectName,
		data.NebulaVersion, data.GroupID, data.ArtifactID)

	if err := writeFile(filepath.Join(dir, "pom.xml"), pomContent); err != nil {
		return err
	}

	// Application.java
	appContent := fmt.Sprintf(`package %s;

import org.springframework.boot.SpringApplication;
import org.springframework.boot.autoconfigure.SpringBootApplication;

@SpringBootApplication
public class %sApplication {

    public static void main(String[] args) {
        SpringApplication.run(%sApplication.class, args);
    }
}
`, data.Package, data.ClassName, data.ClassName)

	if err := writeFile(filepath.Join(srcDir, data.ClassName+"Application.java"), appContent); err != nil {
		return err
	}

	// Controller
	controllerContent := fmt.Sprintf(`package %s.controller;

import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.RequestMapping;
import org.springframework.web.bind.annotation.RestController;

@RestController
@RequestMapping("/api")
public class HelloController {

    @GetMapping("/hello")
    public String hello() {
        return "Hello from %s!";
    }
}
`, data.Package, data.ProjectName)

	if err := writeFile(filepath.Join(srcDir, "controller", "HelloController.java"), controllerContent); err != nil {
		return err
	}

	// Service
	serviceContent := fmt.Sprintf(`package %s.service;

import org.springframework.stereotype.Service;

@Service
public class HelloService {

    public String sayHello(String name) {
        return "Hello, " + name + "!";
    }
}
`, data.Package)

	if err := writeFile(filepath.Join(srcDir, "service", "HelloService.java"), serviceContent); err != nil {
		return err
	}

	// application.yml
	ymlContent := fmt.Sprintf(`server:
  port: 8080

spring:
  application:
    name: %s

nebula:
  rpc:
    http:
      server:
        port: ${server.port}
        context-path: /rpc

management:
  endpoints:
    web:
      exposure:
        include: health,info,nebula-diagnostic
  endpoint:
    health:
      show-details: always
`, data.ProjectName)

	if err := writeFile(filepath.Join(resDir, "application.yml"), ymlContent); err != nil {
		return err
	}

	return nil
}

// createApiModule 创建 API 模块
func (g *Generator) createApiModule(dir string, data TemplateData) error {
	apiPackage := data.Package + ".api"
	srcDir := filepath.Join(dir, "src/main/java", strings.ReplaceAll(apiPackage, ".", "/"))
	resDir := filepath.Join(dir, "src/main/resources/META-INF/spring")

	if err := mkdir(srcDir); err != nil {
		return err
	}
	if err := mkdir(filepath.Join(srcDir, "dto")); err != nil {
		return err
	}
	if err := mkdir(resDir); err != nil {
		return err
	}

	// pom.xml
	pomContent := fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8"?>
<project xmlns="http://maven.apache.org/POM/4.0.0"
         xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance"
         xsi:schemaLocation="http://maven.apache.org/POM/4.0.0
         http://maven.apache.org/xsd/maven-4.0.0.xsd">
    <modelVersion>4.0.0</modelVersion>

    <parent>
        <groupId>org.springframework.boot</groupId>
        <artifactId>spring-boot-starter-parent</artifactId>
        <version>3.5.8</version>
        <relativePath/>
    </parent>

    <groupId>%s</groupId>
    <artifactId>%s-api</artifactId>
    <version>%s</version>
    <packaging>jar</packaging>
    <name>%s API</name>

    <properties>
        <java.version>21</java.version>
        <nebula.version>%s</nebula.version>
    </properties>

    <dependencies>
        <!-- Nebula Starter API -->
        <dependency>
            <groupId>io.nebula</groupId>
            <artifactId>nebula-starter-api</artifactId>
            <version>${nebula.version}</version>
        </dependency>
    </dependencies>
</project>
`, data.GroupID, data.ArtifactID, data.Version, data.ProjectName, data.NebulaVersion)

	if err := writeFile(filepath.Join(dir, "pom.xml"), pomContent); err != nil {
		return err
	}

	// RpcClient
	rpcClientContent := fmt.Sprintf(`package %s;

import io.nebula.rpc.core.annotation.RpcClient;
import %s.dto.HelloDto;

@RpcClient("%s")
public interface HelloRpcClient {

    HelloDto sayHello(String name);
}
`, apiPackage, apiPackage, data.ProjectName)

	if err := writeFile(filepath.Join(srcDir, "HelloRpcClient.java"), rpcClientContent); err != nil {
		return err
	}

	// DTO
	dtoContent := fmt.Sprintf(`package %s.dto;

import lombok.AllArgsConstructor;
import lombok.Data;
import lombok.NoArgsConstructor;

@Data
@NoArgsConstructor
@AllArgsConstructor
public class HelloDto {
    private String message;
}
`, apiPackage)

	if err := writeFile(filepath.Join(srcDir, "dto", "HelloDto.java"), dtoContent); err != nil {
		return err
	}

	// AutoConfiguration
	autoConfigContent := fmt.Sprintf(`package %s;

import io.nebula.rpc.http.client.RpcClientRegistrar;
import org.springframework.boot.autoconfigure.AutoConfiguration;
import org.springframework.context.annotation.Import;

@AutoConfiguration
@Import(RpcClientRegistrar.class)
public class %sApiAutoConfiguration {
}
`, apiPackage, data.ClassName)

	if err := writeFile(filepath.Join(srcDir, data.ClassName+"ApiAutoConfiguration.java"), autoConfigContent); err != nil {
		return err
	}

	// spring.factories
	importsContent := fmt.Sprintf(`%s.%sApiAutoConfiguration
`, apiPackage, data.ClassName)

	if err := writeFile(filepath.Join(resDir, "org.springframework.boot.autoconfigure.AutoConfiguration.imports"), importsContent); err != nil {
		return err
	}

	return nil
}
