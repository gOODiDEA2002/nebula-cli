package generator

import (
	"fmt"
	"path/filepath"
)

// generateWeb 生成 Web 项目
func (g *Generator) generateWeb() error {
	data := g.templateData()
	baseDir := g.opts.ProjectName

	fmt.Println("创建 Web 项目...")

	srcDir := filepath.Join(baseDir, "src/main/java", data.PackagePath)
	resDir := filepath.Join(baseDir, "src/main/resources")
	templateDir := filepath.Join(resDir, "templates")
	staticDir := filepath.Join(resDir, "static")

	// 创建目录
	if err := mkdir(srcDir); err != nil {
		return err
	}
	if err := mkdir(filepath.Join(srcDir, "controller")); err != nil {
		return err
	}
	if err := mkdir(templateDir); err != nil {
		return err
	}
	if err := mkdir(filepath.Join(staticDir, "css")); err != nil {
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
        <dependency>
            <groupId>io.nebula</groupId>
            <artifactId>nebula-starter-web</artifactId>
            <version>${nebula.version}</version>
        </dependency>
        <dependency>
            <groupId>org.springframework.boot</groupId>
            <artifactId>spring-boot-starter-thymeleaf</artifactId>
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
`, data.GroupID, data.ArtifactID, data.Version, data.ProjectName, data.NebulaVersion)

	if err := writeFile(filepath.Join(baseDir, "pom.xml"), pomContent); err != nil {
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
`, data.Package, data.ClassName, data.ClassName)

	if err := writeFile(filepath.Join(srcDir, data.ClassName+"Application.java"), appContent); err != nil {
		return err
	}

	// Controller
	controllerContent := fmt.Sprintf(`package %s.controller;

import org.springframework.stereotype.Controller;
import org.springframework.ui.Model;
import org.springframework.web.bind.annotation.GetMapping;

@Controller
public class IndexController {

    @GetMapping("/")
    public String index(Model model) {
        model.addAttribute("title", "%s");
        return "index";
    }
}
`, data.Package, data.ProjectName)

	if err := writeFile(filepath.Join(srcDir, "controller", "IndexController.java"), controllerContent); err != nil {
		return err
	}

	// application.yml
	ymlContent := fmt.Sprintf(`server:
  port: 8080

spring:
  application:
    name: %s
  thymeleaf:
    cache: false
`, data.ProjectName)

	if err := writeFile(filepath.Join(resDir, "application.yml"), ymlContent); err != nil {
		return err
	}

	// index.html
	htmlContent := `<!DOCTYPE html>
<html xmlns:th="http://www.thymeleaf.org">
<head>
    <meta charset="UTF-8">
    <title th:text="${title}">Title</title>
    <link rel="stylesheet" href="/css/style.css">
</head>
<body>
    <h1 th:text="'Welcome to ' + ${title}">Welcome</h1>
</body>
</html>
`
	if err := writeFile(filepath.Join(templateDir, "index.html"), htmlContent); err != nil {
		return err
	}

	// style.css
	cssContent := `body { font-family: sans-serif; margin: 40px; }
h1 { color: #333; }
`
	if err := writeFile(filepath.Join(staticDir, "css", "style.css"), cssContent); err != nil {
		return err
	}

	return nil
}

// generateGateway 生成网关项目
func (g *Generator) generateGateway() error {
	data := g.templateData()
	baseDir := g.opts.ProjectName

	fmt.Println("创建网关项目...")

	srcDir := filepath.Join(baseDir, "src/main/java", data.PackagePath)
	resDir := filepath.Join(baseDir, "src/main/resources")

	if err := mkdir(srcDir); err != nil {
		return err
	}
	if err := mkdir(filepath.Join(srcDir, "filter")); err != nil {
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
        <dependency>
            <groupId>io.nebula</groupId>
            <artifactId>nebula-starter-gateway</artifactId>
            <version>${nebula.version}</version>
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
`, data.GroupID, data.ArtifactID, data.Version, data.ProjectName, data.NebulaVersion)

	if err := writeFile(filepath.Join(baseDir, "pom.xml"), pomContent); err != nil {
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
`, data.Package, data.ClassName, data.ClassName)

	if err := writeFile(filepath.Join(srcDir, data.ClassName+"Application.java"), appContent); err != nil {
		return err
	}

	// application.yml
	ymlContent := fmt.Sprintf(`server:
  port: 8080

spring:
  application:
    name: %s
  cloud:
    gateway:
      discovery:
        locator:
          enabled: true
          lower-case-service-id: true
      routes:
        - id: example-route
          uri: lb://example-service
          predicates:
            - Path=/api/example/**
          filters:
            - StripPrefix=2

management:
  endpoints:
    web:
      exposure:
        include: health,info,gateway
`, data.ProjectName)

	if err := writeFile(filepath.Join(resDir, "application.yml"), ymlContent); err != nil {
		return err
	}

	return nil
}

// generateLib 生成公共库模块
func (g *Generator) generateLib() error {
	data := g.templateData()
	baseDir := g.opts.ProjectName

	fmt.Println("创建公共库模块...")

	srcDir := filepath.Join(baseDir, "src/main/java", data.PackagePath)

	if err := mkdir(filepath.Join(srcDir, "constants")); err != nil {
		return err
	}
	if err := mkdir(filepath.Join(srcDir, "exception")); err != nil {
		return err
	}
	if err := mkdir(filepath.Join(srcDir, "utils")); err != nil {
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
        <dependency>
            <groupId>io.nebula</groupId>
            <artifactId>nebula-foundation</artifactId>
            <version>${nebula.version}</version>
        </dependency>
        <dependency>
            <groupId>jakarta.validation</groupId>
            <artifactId>jakarta.validation-api</artifactId>
        </dependency>
    </dependencies>
</project>
`, data.GroupID, data.ArtifactID, data.Version, data.ProjectName, data.NebulaVersion)

	if err := writeFile(filepath.Join(baseDir, "pom.xml"), pomContent); err != nil {
		return err
	}

	// Constants
	constantsContent := fmt.Sprintf(`package %s.constants;

public class AppConstants {
    public static final String APP_NAME = "%s";
}
`, data.Package, data.ProjectName)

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
`, data.Package)

	if err := writeFile(filepath.Join(srcDir, "exception", "BusinessException.java"), exceptionContent); err != nil {
		return err
	}

	return nil
}

// generateMinimal 生成最小化项目
func (g *Generator) generateMinimal() error {
	data := g.templateData()
	baseDir := g.opts.ProjectName

	fmt.Println("创建最小化项目...")

	srcDir := filepath.Join(baseDir, "src/main/java", data.PackagePath)
	resDir := filepath.Join(baseDir, "src/main/resources")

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
        <dependency>
            <groupId>io.nebula</groupId>
            <artifactId>nebula-starter-minimal</artifactId>
            <version>${nebula.version}</version>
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
`, data.GroupID, data.ArtifactID, data.Version, data.ProjectName, data.NebulaVersion)

	if err := writeFile(filepath.Join(baseDir, "pom.xml"), pomContent); err != nil {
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
`, data.Package, data.ClassName, data.ClassName)

	if err := writeFile(filepath.Join(srcDir, data.ClassName+"Application.java"), appContent); err != nil {
		return err
	}

	// application.yml
	ymlContent := fmt.Sprintf(`spring:
  application:
    name: %s

logging:
  level:
    root: INFO
`, data.ProjectName)

	if err := writeFile(filepath.Join(resDir, "application.yml"), ymlContent); err != nil {
		return err
	}

	return nil
}

// generateApi 生成 API 模块
func (g *Generator) generateApi() error {
	data := g.templateData()
	return g.createApiModule(g.opts.ProjectName, data)
}
