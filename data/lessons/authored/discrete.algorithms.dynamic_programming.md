# Programação dinâmica

A programação dinâmica resolve um problema armazenando as respostas de subproblemas que se sobrepõem. A tabela é preenchida em uma ordem que torna cada dependência disponível.

## Subestrutura ótima

Um problema tem subestrutura ótima quando uma solução ótima contém soluções ótimas para seus subproblemas. Essa é a condição que permite a uma recorrência calcular a resposta a partir de casos menores. Sem ela, uma tabela de valores de subproblemas não se comporia.

## A recorrência da tabela

O estado registra a parte do problema que resta. A recorrência expressa o valor em um estado por meio de estados menores. Preencher a tabela do menor para o maior fornece cada valor uma única vez.

## Contagem e reconstrução

Uma tabela pode contar soluções, além de encontrar um ótimo. Uma tabela de escolhas separada registra qual transição produziu cada valor. Seguir as escolhas reconstrói uma solução ótima, enquanto a entrada final da tabela fornece seu valor.

As três seções formam uma cadeia. A primeira nomeia o objeto, a segunda realiza o cálculo e a terceira lê o resultado no contexto. A prática pede uma família de cada seção para que os três movimentos permaneçam conectados.
