package main

import (
  "fmt"
  "bufio"
  "os"
)

func main(){

  //Cria um array utilizando a função utilitaria make()
  counts := make(map[string]int)

  //Pega os caminhos dos arquivos vindos como argumento
  //na linha de comando
  files := os.Args[1:]
  
  //Verifica se files é 0
  //Se for, ele lê a entrada do teclado ao inves de arquivos
  if len(files) == 0{
    countLines(os.Stdin, counts)
  } else {

    //Lê os valores de cada item de files, sem usar o indice
    for _, arg := range files {

      //O metodo Open entrega uma variavel com o arquivo e uma de
      //erro se houver
      f, err := os.Open(arg)
      
      //Se err não for nulo, então houve erro
      //e a mesma é impressa no terminal
      if err != nil {
        fmt.Fprintf(os.Stderr, "dup2: %v\n", err)

        //depois do erro, o loop for continua 
        continue
      }

      //conta as linhas repetidas
      countLines(f, counts)

      //fecha o arquivo
      f.Close()
    }
  }

  //percorre o array com line sendo a chave e n sendo o valor
  for line, n := range counts {

    //Se valor for maior que 1, ele printa sua chave e valor
    if n > 1 {
      fmt.Printf("%d\t%s\n", n, line)
    }
  }
}

//Função que ira ler os arquivos. Rece um ponteiro de os.File e 
//recebe por referência a variavel counts. Como é por referencia
//cafa mudança será aplicada a variavel original dentro de main
func countLines(f *os.File, counts map[string]int){ 

  //Cria um objeto para leitura do teclado
  input := bufio.NewScanner(f)

  //Lê as entradas do teclado depois do Enter
  //É basicamente um loop while
  for input.Scan() {
    counts[input.Text()]++
  }
}
