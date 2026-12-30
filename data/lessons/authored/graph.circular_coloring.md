# Coloração circular

A coloração circular substitui a paleta discreta por um círculo de circunferência \(k\), com vértices adjacentes exigidos a uma distância mínima entre si.

## A definição

Uma coloração \((k,d)\) mapeia os vértices para pontos de um círculo de circunferência \(k\), de modo que vértices adjacentes estejam a uma distância circular de pelo menos \(d\). O número cromático circular \(\chi_c(G)\) é o ínfimo de \(k/d\) sobre tais colorações.

## Interpolação cromática

Todo grafo satisfaz \(\chi(G)-1<\chi_c(G)\le\chi(G)\). O número cromático circular, portanto, refina o número cromático comum, e valores inteiros ocorrem exatamente quando os dois coincidem.

## Ciclos

Um ciclo par tem \(\chi_c=2\). Um ciclo ímpar \(C_{2k+1}\) tem \(\chi_c=2+1/k\), de modo que \(C_5\) tem \(5/2\) e \(C_7\) tem \(7/3\). Esses são os exemplos padrão de números cromáticos circulares não inteiros.

Para verificar sua compreensão, posicione os vértices sobre um círculo, compare com o número cromático e trate de um ciclo par.

Um círculo com uma distância mínima interpola entre os números cromáticos inteiros.
