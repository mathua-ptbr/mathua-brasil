# Conjuntos enumeráveis e não enumeráveis

Dois conjuntos têm a mesma **cardinalidade** quando existe uma bijeção entre eles. É essa definição que torna as cardinalidades infinitas comparáveis: os inteiros pares e os inteiros são associados por \(n \mapsto 2n\), então têm o mesmo tamanho apesar de um ser subconjunto próprio do outro.

## Cardinalidade como bijeção

Um conjunto é **enumerável** quando é finito ou está em bijeção com os números naturais, o que significa que seus elementos podem ser listados em uma sequência que acaba alcançando todos eles. A lista é a testemunha; uma bijeção é a mesma informação escrita como uma função.

Este é o primeiro ponto em que "mesmo tamanho" deixa de significar "mesma quantidade de elementos". A bijeção é a definição, e a intuição de subconjunto próprio é o que a definição substitui.

## Conjuntos enumeráveis

Os inteiros são enumeráveis: liste \(0, 1, -1, 2, -2, \dots\). Os números racionais também são enumeráveis, listando as frações pela soma do numerador e do denominador, o que percorre a grade na diagonal e alcança todas as frações.

Os números algébricos, raízes de polinômios com coeficientes inteiros, são enumeráveis, porque há uma quantidade enumerável de tais polinômios e cada um tem um número finito de raízes. As cadeias binárias finitas são enumeráveis: liste-as por comprimento e, dentro de cada comprimento, em ordem lexicográfica.

## O argumento diagonal de Cantor

Os números reais não são enumeráveis. Suponha que os reais em \((0,1)\) pudessem ser listados como decimais \(0.d_{n1}d_{n2}\dots\). Construa um número cujo \(n\)-ésimo dígito difere de \(d_{nn}\); ele difere do \(n\)-ésimo número listado na posição \(n\), logo não está na lista, e a lista deveria ser completa.

O mesmo argumento mostra que o conjunto das partes de qualquer conjunto é maior que o conjunto, e que o conjunto das funções dos naturais para dois valores é não enumerável. O padrão é sempre o mesmo: suponha uma lista completa e depois construa o objeto que escapa dela.
