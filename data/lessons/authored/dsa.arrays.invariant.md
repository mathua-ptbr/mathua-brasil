# Arrays, laços e invariantes de laço

Objetivo: enunciar e verificar um invariante que explique por que um laço calcula o que afirma, e então usar uma variante para provar a terminação. Um invariante é a ponte entre o código de um algoritmo e sua prova de correção, e é o primeiro ponto em que esta sequência exige raciocínio em vez de aritmética.

Um array é um bloco de tamanho fixo de células indexadas. Um algoritmo que percorre um array faz uma afirmação sobre a parte que já processou e a parte que ainda não processou. Essa afirmação, verdadeira antes de o laço começar e preservada por cada iteração, é o invariante de laço.

## O invariante de laço

Para a ordenação por inserção, após as primeiras \(k\) iterações o prefixo \(A[1..k+1]\) está ordenado e contém exatamente as primeiras \(k+1\) chaves originais. A inicialização vale para \(k=0\), pois um prefixo de um elemento está ordenado. A manutenção vale porque a próxima chave é inserida em sua posição correta no prefixo ordenado. A terminação fornece um array totalmente ordenado quando \(k=n-1\). Cada uma das três obrigações é separada, e uma prova que verifica apenas a manutenção está incompleta.

Uma afirmação que apenas descreve o código, como "o laço foi executado \(k\) vezes", não é um invariante. Um invariante útil restringe os dados de modo que implique a pós-condição na saída.

## Traçando uma passagem

Trace uma passagem de inserção ou de seleção escrevendo o array após cada iteração externa. O traço revela se a implementação desloca ou troca, se trabalha da esquerda para a direita ou da direita para a esquerda e se chaves iguais mantêm sua ordem original. Um traço também é um detector de contraexemplos: um único array no qual o invariante enunciado falha já basta para refutá-lo, e essa é uma prova legítima e muitas vezes mais rápida de incorreção.

## Terminação e variantes

Uma variante é uma quantidade que é um inteiro não negativo, decresce a cada iteração e chega a zero na saída. Para um laço com limites \(i < j\) que move \(i\) para cima e \(j\) para baixo, a diferença \(j-i\) decresce de dois em dois, então o número de iterações é \(\lceil (j-i)/2 \rceil\). A correção precisa do invariante; a terminação precisa da variante. Um laço pode ser correto no sentido de que seu invariante vale sempre que ele termina e ainda assim não terminar, e é por isso que ambos os objetos são nomeados.

O estudante deve ser capaz de propor um invariante, testá-lo no estado inicial e em uma iteração e fornecer uma variante que limite o número de iterações.

## Definição

Um invariante de laço é uma afirmação \(I\) que vale antes de o laço começar, é preservada por cada iteração e, portanto, vale quando o laço termina. Para uma varredura que calcula um máximo, o invariante é: após processar as primeiras \(i\) entradas, a variável `best` é igual à maior dessas entradas.

## Exemplo resolvido

Percorra \([3, 7, 2, 9, 5]\) em busca de seu máximo. Antes do laço, sem nenhuma entrada processada, o invariante é vazio. Após a entrada 1, `best` é 3. Após a entrada 2, 7 é maior, então `best` passa a ser 7. As entradas 3 e 4 deixam `best` em 7 e depois o definem como 9. A entrada 5 o deixa em 9. O laço termina com \(i = 5\), então o invariante diz que `best` é o máximo de todas as cinco entradas, que é 9. A varredura realiza exatamente cinco comparações, uma por entrada após a primeira. Não é necessária nenhuma passagem pelo array depois.

## Dedução

O argumento tem três partes. **Inicialização:** antes da primeira iteração nada foi processado, então o invariante vale de forma vazia. **Preservação:** suponha que `best` seja o máximo das primeiras \(i\) entradas. A próxima entrada \(a_{i+1}\) é maior que `best` ou não. Se for, a atualização faz `best` igual a \(a_{i+1}\), que é o máximo das primeiras \(i+1\) entradas. Se não for, o `best` antigo já supera \(a_{i+1}\), então ele permanece o máximo. De qualquer modo, o invariante vale para \(i+1\). **Terminação:** o laço para quando \(i = n\), e o invariante então enuncia o resultado diretamente.

O invariante também explica por que o valor inicial importa. Começar pela primeira entrada em vez de por zero é correto para arrays de números quaisquer, mas errado quando todas as entradas são negativas; começar de \(-\infty\) ou da primeira entrada com o laço iniciando na segunda mantém o caso base verdadeiro.

### Erro comum

Um traço que verifica o invariante apenas no final não prova nada. O passo de preservação é todo o argumento, e uma atualização que esquece de comparar a nova entrada com o máximo atual passa em uma verificação de fim de laço em algumas entradas e falha em outras.

## Conceitos relacionados

Esta aula se baseia em Modelos de custo e notação assintótica e Invariantes de laço e fornece a base para Merge sort: intercalação, estabilidade e recorrência, Heaps, heapsort e filas de prioridades, Busca binária e invariantes de busca ordenada e Tabelas hash, fator de carga e redimensionamento amortizado.
