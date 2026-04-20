package internal

import (
	"fmt"
	"os"
)

func Create(projectName, javaVersion string) {
	if projectName == "" {
		fmt.Println("Nome do projeto não recebido")
	}

	mainPath := fmt.Sprintf("%s/src/main/java/com/%s", projectName, projectName)
	err := os.MkdirAll(mainPath, 0755)
	if err != nil {
		fmt.Printf("Erro ao criar projeto: %s", err.Error())
		return
	}

	testPath := fmt.Sprintf("%s/src/test", projectName)
	err = os.Mkdir(testPath, 0755)
	if err != nil {
		fmt.Printf("Erro ao criar projeto: %s", err.Error())
		return
	}

	fmt.Println("Caminho criado com sucesso")

	err = CreatePom(projectName, javaVersion)
	if err != nil {
		fmt.Printf("Erro ao criar arquivo pom.xml: %s", err)
		return
	}
	fmt.Println("Arquivo pom.xml criado com sucesso")

	err = CreateMainJava(projectName)
	if err != nil {
		fmt.Printf("Erro ao criar arquivo Main.java: %s", err)
		return
	}
	fmt.Println("Arquivo Main.java criado com sucesso")
	fmt.Println("Projeto criado com sucesso")
}

func CreateMainJava(projectName string) error {
	content := fmt.Sprintf(
		`
package com.%s;

public class Main {

    public static void main(String[] args) {
        System.out.println("Criado com QuickMaven!");
    }

}
		`, projectName)

	path := fmt.Sprintf("%s/src/main/java/com/%s/Main.java", projectName, projectName)
	inputContent := []byte(content)
	err := os.WriteFile(path, inputContent, 0644)
	if err != nil {
		return err
	}

	return nil
}

func CreatePom(projectName, javaVersion string) error {
	var checkedJavaVersion string
	if javaVersion == "" {
		checkedJavaVersion = "17"
	} else {
		checkedJavaVersion = javaVersion
	}

	content := fmt.Sprintf(
		`
<project xmlns="http://maven.apache.org/POM/4.0.0"
         xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance"
         xsi:schemaLocation="http://maven.apache.org/POM/4.0.0 
         http://maven.apache.org/xsd/maven-4.0.0.xsd">

    <!-- Versão do modelo -->
    <modelVersion>4.0.0</modelVersion>

    <!-- Identificação do projeto -->
    <groupId>com.%s</groupId>
    <artifactId>%s</artifactId>
    <version>1.0-SNAPSHOT</version>
    <name>%s</name>
    <description>Projeto Maven gerado automaticamente</description>

    <!-- Configurações gerais -->
    <properties>
        <maven.compiler.source>%s</maven.compiler.source>
        <maven.compiler.target>%s</maven.compiler.target>
        <project.build.sourceEncoding>UTF-8</project.build.sourceEncoding>
    </properties>

    <!-- Dependências -->
    <dependencies>
    </dependencies>

    <!-- Build -->
    <build>
        <plugins>
            <!-- Plugin de compilação -->
            <plugin>
                <groupId>org.apache.maven.plugins</groupId>
                <artifactId>maven-compiler-plugin</artifactId>
                <version>3.11.0</version>
                <configuration>
                    <source>17</source>
                    <target>17</target>
                </configuration>
            </plugin>

            <!-- Plugin para rodar o projeto -->
            <plugin>
                <groupId>org.codehaus.mojo</groupId>
                <artifactId>exec-maven-plugin</artifactId>
                <version>3.1.0</version>
                <configuration>
                    <mainClass>com.%s.Main</mainClass>
                </configuration>
            </plugin>

            <!-- Plugin de testes -->
            <plugin>
                <groupId>org.apache.maven.plugins</groupId>
                <artifactId>maven-surefire-plugin</artifactId>
                <version>3.2.5</version>
            </plugin>

        </plugins>
    </build>

</project>
		`, projectName, projectName, projectName, checkedJavaVersion, checkedJavaVersion, projectName)

	inputContent := []byte(content)
	path := fmt.Sprintf("%s/pom.xml", projectName)
	err := os.WriteFile(path, inputContent, 0644)
	if err != nil {
		return err
	}

	return nil
}
