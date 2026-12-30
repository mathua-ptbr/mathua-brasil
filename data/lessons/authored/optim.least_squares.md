# Objetivos de mínimos quadrados

Um problema de mínimos quadrados minimiza a distância ao quadrado entre um modelo e os dados. Suas equações normais são lineares.

## O objetivo

O resíduo é os dados menos o modelo, e o objetivo é a soma dos resíduos ao quadrado. Elevar ao quadrado torna o objetivo suave e convexo.

## As equações normais

Igualar o gradiente a zero fornece um sistema linear com a transposta vezes a matriz do lado esquerdo. O lado direito é a transposta vezes os dados.

## Resíduo na solução

No ótimo, o resíduo é ortogonal às colunas da matriz. Essa ortogonalidade é o conteúdo geométrico das equações normais.

Para verificar seu entendimento, calcule um resíduo, monte o lado esquerdo e compute o resíduo.

Mínimos quadrados é o ponto de encontro da álgebra linear com a otimização.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva um exemplo numérico de cada uma antes de prosseguir. Escreva o primeiro passo de cada exemplo antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se um exemplo não se resolver, refaça-o com coeficientes menores e confira o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência indica um sinal ou uma ordem de operações, não uma aproximação.
