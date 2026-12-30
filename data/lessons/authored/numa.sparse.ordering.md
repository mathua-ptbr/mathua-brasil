# Ordenações que reduzem o preenchimento

Uma ordenação que reduz o preenchimento permuta linhas e colunas antes da fatoração, de modo que a eliminação crie menos novos elementos não nulos. A permutação altera o custo e nunca a solução.

## Heurísticas locais

O grau mínimo elimina primeiro o vértice de menor grau. Já o Reverse Cuthill-McKee reduz a largura de banda, o que ajuda solucionadores de banda.

## Dissecação aninhada

A ordenação por separadores recursivos é adequada a malhas de elementos finitos. Ela fornece preenchimento assintoticamente ótimo para grades bidimensionais e tridimensionais.

## Compromissos

Encontrar a ordem ótima é NP-difícil, então todo método prático é uma heurística. A fatoração simbólica mede o resultado antes de começar a fase numérica.

Para verificar sua compreensão, escolha o grau mínimo, encontre um separador e reconheça o problema difícil.

Todo solucionador direto esparso começa escolhendo uma ordem.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva um exemplo numérico de cada uma antes de prosseguir. Escreva o primeiro passo de cada exemplo antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se um exemplo não se resolver, redesenhe-o com coeficientes menores e confira o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência indica um sinal ou uma ordem de operações, não uma aproximação.
