package generator

import (
	"fmt"
	"path/filepath"
	"strings"
)

// generateMultiService 生成多模块微服务项目
func (g *Generator) generateMultiService() error {
	data := g.templateData()
	baseDir := g.opts.ProjectName

	fmt.Println("创建多模块微服务项目...")

	// 创建根目录
	if err := mkdir(baseDir); err != nil {
		return err
	}

	// 根 pom.xml
	if err := g.createRootPom(baseDir, data); err != nil {
		return err
	}

	// 公共库模块
	if data.IncludeLib {
		libDir := filepath.Join(baseDir, data.ProjectName+"-lib")
		if err := g.createLibModule(libDir, data); err != nil {
			return err
		}
	}

	// 服务模块
	for _, svc := range data.Services {
		svcData := data
		svcData.ProjectName = svc
		svcData.ClassName = toPascalCase(svc)
		svcPackage := data.Package + "." + strings.ReplaceAll(svc, "-", "")
		svcData.Package = svcPackage
		svcData.PackagePath = strings.ReplaceAll(svcPackage, ".", "/")

		// API 模块
		apiDir := filepath.Join(baseDir, g.opts.ProjectName+"-"+svc+"-api")
		if err := g.createServiceApiModule(apiDir, svcData, data); err != nil {
			return err
		}

		// 服务实现
		svcDir := filepath.Join(baseDir, g.opts.ProjectName+"-"+svc)
		if err := g.createServiceImplModule(svcDir, svcData, data); err != nil {
			return err
		}
	}

	// 网关模块
	if data.IncludeGateway {
		gatewayDir := filepath.Join(baseDir, data.ProjectName+"-gateway")
		if err := g.createGatewayModule(gatewayDir, data); err != nil {
			return err
		}
	}

	// README
	readme := g.createMultiServiceReadme(data)
	if err := writeFile(filepath.Join(baseDir, "README.md"), readme); err != nil {
		return err
	}

	return nil
}

func (g *Generator) createRootPom(baseDir string, data TemplateData) error {
	var modules []string
	
	if data.IncludeLib {
		modules = append(modules, data.ProjectName+"-lib")
	}
	
	for _, svc := range data.Services {
		modules = append(modules, g.opts.ProjectName+"-"+svc+"-api")
		modules = append(modules, g.opts.ProjectName+"-"+svc)
	}
	
	if data.IncludeGateway {
		modules = append(modules, data.ProjectName+"-gateway")
	}

	moduleXml := ""
	for _, m := range modules {
		moduleXml += fmt.Sprintf("        <module>%s</module>\n", m)
	}

	pomContent := fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8"?>
<project xmlns="http://maven.apache.org/POM/4.0.0"
         xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance"
         xsi:schemaLocation="http://maven.apache.org/POM/4.0.0
         http://maven.apache.org/xsd/maven-4.0.0.xsd">
    <modelVersion>4.0.0</modelVersion>

    <parent>
        <groupId>io.nebula</groupId>
        <artifactId>nebula-parent</artifactId>
        <version>%s</version>
        <relativePath/>
    </parent>

    <groupId>%s</groupId>
    <artifactId>%s-parent</artifactId>
    <version>%s</version>
    <packaging>pom</packaging>
    <name>%s</name>

    <properties>
        <revision>%s</revision>
        <nebula.version>%s</nebula.version>
    </properties>

    <modules>
%s    </modules>

    <dependencyManagement>
        <dependencies>
            <!-- 本项目模块 -->
%s        </dependencies>
    </dependencyManagement>
</project>
`, data.NebulaVersion, data.GroupID, data.ProjectName, data.Version, 
   data.ProjectName, data.Version, data.NebulaVersion, moduleXml,
   g.createDependencyManagement(data))

	return writeFile(filepath.Join(baseDir, "pom.xml"), pomContent)
}

func (g *Generator) createDependencyManagement(data TemplateData) string {
	var deps strings.Builder
	
	if data.IncludeLib {
		deps.WriteString(fmt.Sprintf(`            <dependency>
                <groupId>%s</groupId>
                <artifactId>%s-lib</artifactId>
                <version>${revision}</version>
            </dependency>
`, data.GroupID, data.ProjectName))
	}
	
	for _, svc := range data.Services {
		deps.WriteString(fmt.Sprintf(`            <dependency>
                <groupId>%s</groupId>
                <artifactId>%s-%s-api</artifactId>
                <version>${revision}</version>
            </dependency>
`, data.GroupID, g.opts.ProjectName, svc))
	}
	
	return deps.String()
}

func (g *Generator) createLibModule(dir string, data TemplateData) error {
	libPackage := data.Package + ".lib"
	srcDir := filepath.Join(dir, "src/main/java", strings.ReplaceAll(libPackage, ".", "/"))

	if err := mkdir(filepath.Join(srcDir, "constants")); err != nil {
		return err
	}
	if err := mkdir(filepath.Join(srcDir, "exception")); err != nil {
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
        <groupId>%s</groupId>
        <artifactId>%s-parent</artifactId>
        <version>${revision}</version>
        <relativePath>../pom.xml</relativePath>
    </parent>

    <artifactId>%s-lib</artifactId>
    <name>%s - Common Library</name>
    <packaging>jar</packaging>

    <dependencies>
        <dependency>
            <groupId>io.nebula</groupId>
            <artifactId>nebula-foundation</artifactId>
        </dependency>
        <dependency>
            <groupId>jakarta.validation</groupId>
            <artifactId>jakarta.validation-api</artifactId>
        </dependency>
    </dependencies>
</project>
`, data.GroupID, data.ProjectName, data.ProjectName, data.ProjectName)

	if err := writeFile(filepath.Join(dir, "pom.xml"), pomContent); err != nil {
		return err
	}

	// Constants
	constantsContent := fmt.Sprintf(`package %s.constants;

public class AppConstants {
    public static final String APP_NAME = "%s";
}
`, libPackage, data.ProjectName)

	if err := writeFile(filepath.Join(srcDir, "constants", "AppConstants.java"), constantsContent); err != nil {
		return err
	}

	// Exception
	exceptionContent := fmt.Sprintf(`package %s.exception;

public class BusinessException extends RuntimeException {
    private final String code;

    public BusinessException(String code, String message) {
        super(message);
        this.code = code;
    }

    public String getCode() {
        return code;
    }
}
`, libPackage)

	return writeFile(filepath.Join(srcDir, "exception", "BusinessException.java"), exceptionContent)
}

func (g *Generator) createServiceApiModule(dir string, svcData, rootData TemplateData) error {
	apiPackage := svcData.Package + ".api"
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
        <groupId>%s</groupId>
        <artifactId>%s-parent</artifactId>
        <version>${revision}</version>
        <relativePath>../pom.xml</relativePath>
    </parent>

    <artifactId>%s-%s-api</artifactId>
    <name>%s - %s API</name>
    <packaging>jar</packaging>

    <dependencies>
        <dependency>
            <groupId>io.nebula</groupId>
            <artifactId>nebula-starter-api</artifactId>
        </dependency>
    </dependencies>
</project>
`, rootData.GroupID, rootData.ProjectName, g.opts.ProjectName, svcData.ProjectName,
   rootData.ProjectName, svcData.ClassName)

	if err := writeFile(filepath.Join(dir, "pom.xml"), pomContent); err != nil {
		return err
	}

	// RpcClient
	rpcClientContent := fmt.Sprintf(`package %s;

import io.nebula.rpc.core.annotation.RpcClient;
import %s.dto.%sDto;

@RpcClient("%s-%s")
public interface %sRpcClient {

    %sDto getById(Long id);
}
`, apiPackage, apiPackage, svcData.ClassName, g.opts.ProjectName, svcData.ProjectName,
   svcData.ClassName, svcData.ClassName)

	if err := writeFile(filepath.Join(srcDir, svcData.ClassName+"RpcClient.java"), rpcClientContent); err != nil {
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
public class %sDto {
    private Long id;
    private String name;
}
`, apiPackage, svcData.ClassName)

	if err := writeFile(filepath.Join(srcDir, "dto", svcData.ClassName+"Dto.java"), dtoContent); err != nil {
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
`, apiPackage, svcData.ClassName)

	if err := writeFile(filepath.Join(srcDir, svcData.ClassName+"ApiAutoConfiguration.java"), autoConfigContent); err != nil {
		return err
	}

	// imports
	importsContent := fmt.Sprintf(`%s.%sApiAutoConfiguration
`, apiPackage, svcData.ClassName)

	return writeFile(filepath.Join(resDir, "org.springframework.boot.autoconfigure.AutoConfiguration.imports"), importsContent)
}

func (g *Generator) createServiceImplModule(dir string, svcData, rootData TemplateData) error {
	srcDir := filepath.Join(dir, "src/main/java", svcData.PackagePath)
	resDir := filepath.Join(dir, "src/main/resources")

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
	var libDep string
	if rootData.IncludeLib {
		libDep = fmt.Sprintf(`
        <dependency>
            <groupId>%s</groupId>
            <artifactId>%s-lib</artifactId>
        </dependency>`, rootData.GroupID, rootData.ProjectName)
	}

	pomContent := fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8"?>
<project xmlns="http://maven.apache.org/POM/4.0.0"
         xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance"
         xsi:schemaLocation="http://maven.apache.org/POM/4.0.0
         http://maven.apache.org/xsd/maven-4.0.0.xsd">
    <modelVersion>4.0.0</modelVersion>

    <parent>
        <groupId>%s</groupId>
        <artifactId>%s-parent</artifactId>
        <version>${revision}</version>
        <relativePath>../pom.xml</relativePath>
    </parent>

    <artifactId>%s-%s</artifactId>
    <name>%s - %s Service</name>
    <packaging>jar</packaging>

    <dependencies>
        <dependency>
            <groupId>%s</groupId>
            <artifactId>%s-%s-api</artifactId>
        </dependency>%s
        <dependency>
            <groupId>io.nebula</groupId>
            <artifactId>nebula-starter-service</artifactId>
        </dependency>
        <dependency>
            <groupId>org.springframework.boot</groupId>
            <artifactId>spring-boot-starter-web</artifactId>
        </dependency>
        <dependency>
            <groupId>org.springframework.boot</groupId>
            <artifactId>spring-boot-starter-actuator</artifactId>
        </dependency>
        <dependency>
            <groupId>org.projectlombok</groupId>
            <artifactId>lombok</artifactId>
            <optional>true</optional>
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
`, rootData.GroupID, rootData.ProjectName, g.opts.ProjectName, svcData.ProjectName,
   rootData.ProjectName, svcData.ClassName, rootData.GroupID, g.opts.ProjectName, 
   svcData.ProjectName, libDep)

	if err := writeFile(filepath.Join(dir, "pom.xml"), pomContent); err != nil {
		return err
	}

	// Application
	appContent := fmt.Sprintf(`package %s;

import org.springframework.boot.SpringApplication;
import org.springframework.boot.autoconfigure.SpringBootApplication;

@SpringBootApplication
public class %sApplication {
    public static void main(String[] args) {
        SpringApplication.run(%sApplication.class, args);
    }
}
`, svcData.Package, svcData.ClassName, svcData.ClassName)

	if err := writeFile(filepath.Join(srcDir, svcData.ClassName+"Application.java"), appContent); err != nil {
		return err
	}

	// Controller
	controllerContent := fmt.Sprintf(`package %s.controller;

import org.springframework.web.bind.annotation.*;

@RestController
@RequestMapping("/api/%s")
public class %sController {

    @GetMapping("/{id}")
    public String getById(@PathVariable Long id) {
        return "%s: " + id;
    }
}
`, svcData.Package, svcData.ProjectName, svcData.ClassName, svcData.ClassName)

	if err := writeFile(filepath.Join(srcDir, "controller", svcData.ClassName+"Controller.java"), controllerContent); err != nil {
		return err
	}

	// application.yml
	port := 8001
	for i, s := range rootData.Services {
		if s == svcData.ProjectName {
			port = 8001 + i
			break
		}
	}

	ymlContent := fmt.Sprintf(`server:
  port: %d

spring:
  application:
    name: %s-%s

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
`, port, g.opts.ProjectName, svcData.ProjectName)

	return writeFile(filepath.Join(resDir, "application.yml"), ymlContent)
}

func (g *Generator) createGatewayModule(dir string, data TemplateData) error {
	gatewayPackage := data.Package + ".gateway"
	srcDir := filepath.Join(dir, "src/main/java", strings.ReplaceAll(gatewayPackage, ".", "/"))
	resDir := filepath.Join(dir, "src/main/resources")

	if err := mkdir(srcDir); err != nil {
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
        <groupId>%s</groupId>
        <artifactId>%s-parent</artifactId>
        <version>${revision}</version>
        <relativePath>../pom.xml</relativePath>
    </parent>

    <artifactId>%s-gateway</artifactId>
    <name>%s - Gateway</name>
    <packaging>jar</packaging>

    <dependencies>
        <dependency>
            <groupId>io.nebula</groupId>
            <artifactId>nebula-starter-gateway</artifactId>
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
`, data.GroupID, data.ProjectName, data.ProjectName, data.ProjectName)

	if err := writeFile(filepath.Join(dir, "pom.xml"), pomContent); err != nil {
		return err
	}

	// Application
	appContent := fmt.Sprintf(`package %s;

import org.springframework.boot.SpringApplication;
import org.springframework.boot.autoconfigure.SpringBootApplication;

@SpringBootApplication
public class GatewayApplication {
    public static void main(String[] args) {
        SpringApplication.run(GatewayApplication.class, args);
    }
}
`, gatewayPackage)

	if err := writeFile(filepath.Join(srcDir, "GatewayApplication.java"), appContent); err != nil {
		return err
	}

	// application.yml - 生成路由配置
	var routes strings.Builder
	for i, svc := range data.Services {
		routes.WriteString(fmt.Sprintf(`        - id: %s-route
          uri: lb://%s-%s
          predicates:
            - Path=/api/%s/**
          filters:
            - StripPrefix=2
`, svc, g.opts.ProjectName, svc, svc))
		if i < len(data.Services)-1 {
			routes.WriteString("\n")
		}
	}

	ymlContent := fmt.Sprintf(`server:
  port: 8080

spring:
  application:
    name: %s-gateway
  cloud:
    gateway:
      discovery:
        locator:
          enabled: true
          lower-case-service-id: true
      routes:
%s

management:
  endpoints:
    web:
      exposure:
        include: health,info,gateway
`, data.ProjectName, routes.String())

	return writeFile(filepath.Join(resDir, "application.yml"), ymlContent)
}

func (g *Generator) createMultiServiceReadme(data TemplateData) string {
	var modules strings.Builder
	
	if data.IncludeLib {
		modules.WriteString(fmt.Sprintf("- **%s-lib**: 公共库模块\n", data.ProjectName))
	}
	
	for _, svc := range data.Services {
		modules.WriteString(fmt.Sprintf("- **%s-%s-api**: %s 服务 API\n", g.opts.ProjectName, svc, toPascalCase(svc)))
		modules.WriteString(fmt.Sprintf("- **%s-%s**: %s 服务实现\n", g.opts.ProjectName, svc, toPascalCase(svc)))
	}
	
	if data.IncludeGateway {
		modules.WriteString(fmt.Sprintf("- **%s-gateway**: API 网关\n", data.ProjectName))
	}

	return fmt.Sprintf(`# %s

基于 Nebula 框架的微服务项目。

## 模块说明

%s

## 快速开始

### 编译

`+"```bash"+`
mvn clean package -DskipTests
`+"```"+`

### 启动服务

`+"```bash"+`
# 启动各服务 (在不同终端)
%s
`+"```"+`

## 环境要求

- Java 21+
- Maven 3.6+
- Nacos 2.x (服务发现)
- Redis (分布式锁)
`, data.ProjectName, modules.String(), g.getStartupCommands(data))
}

func (g *Generator) getStartupCommands(data TemplateData) string {
	var cmds strings.Builder
	for _, svc := range data.Services {
		cmds.WriteString(fmt.Sprintf("java -jar %s-%s/target/%s-%s-*.jar\n", 
			g.opts.ProjectName, svc, g.opts.ProjectName, svc))
	}
	if data.IncludeGateway {
		cmds.WriteString(fmt.Sprintf("java -jar %s-gateway/target/%s-gateway-*.jar\n", 
			data.ProjectName, data.ProjectName))
	}
	return cmds.String()
}
