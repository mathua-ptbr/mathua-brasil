# Componentes principais com kernel

Os componentes principais com kernel realizam a análise de componentes principais em um espaço de características sem calcular suas coordenadas. Os autovetores da matriz de Gram centrada fornecem as projeções.

## Centralização

A matriz de Gram é centralizada subtraindo-se as médias das linhas, as médias das colunas e a média geral. Sem a centralização, os componentes não têm média zero no espaço de características.

## O problema de autovalores

Um conjunto de dados com \(n\) pontos gera um problema de autovalores \(n \times n\). O número de autovalores não nulos é, no máximo, a dimensão do espaço de características.

## Projeção

Um ponto de teste é projetado sobre um componente por meio de valores de kernel em relação aos pontos de treinamento. Cada projeção custa \(n\) avaliações de kernel.

Para verificar sua compreensão, subtraia as médias das linhas, dimensione a matriz e calcule os kernels.

O PCA com kernel encontra direções não lineares com um problema linear de autovalores sobre a matriz de Gram.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva um exemplo numérico de cada uma antes de prosseguir. Escreva o primeiro passo de cada exemplo antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se um exemplo não se resolver, refaça-o com números menores e verifique o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência indica um sinal ou uma ordem de operações, não uma aproximação.
