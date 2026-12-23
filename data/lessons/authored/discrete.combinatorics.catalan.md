# Números de Catalan

## Parênteses balanceados

Uma sequência de parênteses é **balanceada** quando todo prefixo tem pelo menos tantos parênteses de abertura quanto de fechamento, e a sequência inteira tem quantidades iguais. Com 3 pares há \(\binom{6}{3} = 20\) sequências no total, e apenas 5 delas são balanceadas.

Essa contagem é o terceiro número de Catalan, e a sequência começa com \(1, 1, 2, 5, 14, 42, 132, 429\) para \(n = 0, 1, 2, \ldots\).

## A recorrência

O número de Catalan \(C_n\) conta as sequências balanceadas de \(n\) pares e satisfaz

\[C_{n+1} = \sum_{i=0}^{n} C_i\, C_{n-i},\]

com \(C_0 = 1\). A soma divide uma sequência balanceada no parêntese que fecha o seu primeiro parêntese de abertura: o que está dentro é uma sequência balanceada, e o que vem depois é outra, e é por isso que o produto de dois números de Catalan aparece dentro do somatório.

Uma forma fechada é

\[C_n = \frac{1}{n+1}\binom{2n}{n}.\]

A divisão por \(n+1\) é exata para todo \(n\), então a forma fechada calcula um número inteiro mesmo estando escrita como uma fração.

## Onde eles aparecem

Muitos problemas que parecem não ter relação compartilham essa contagem, porque cada um pode ser cortado em um primeiro retorno da mesma forma que os parênteses são cortados. Triangulações de um polígono convexo com \(n+2\) lados, árvores binárias completas com \(n+1\) folhas, caminhos monótonos que não cruzam a diagonal e as maneiras de colocar parênteses em um produto de \(n+1\) fatores são todos \(C_n\).

Reconhecer uma dessas formas é a habilidade prática: a contagem em si é uma fórmula, e escolher a fórmula é o trabalho.
