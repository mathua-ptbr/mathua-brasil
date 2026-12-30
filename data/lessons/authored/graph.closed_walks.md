# Caminhadas fechadas e autovalores

O traço de uma potência da matriz de adjacência conta caminhadas fechadas, o que liga as contagens de caminhadas ao espectro.

## A identidade

O número de caminhadas fechadas de comprimento \(k\) é igual a \(\sum_i \lambda_i^k\), o traço de \(A^k\). Cada caminhada fechada contribui para uma entrada diagonal da potência.

## Comprimentos pequenos

Para \(k=2\) a contagem é \(2m\), o dobro do número de arestas. Para \(k=3\) a contagem é seis vezes o número de triângulos, porque cada triângulo sustenta seis pontos de partida e direções.

## Caminhadas abertas

O número de caminhadas de comprimento \(k\) do vértice \(i\) ao vértice \(j\) é a entrada \((i,j)\) de \(A^k\). Um único passo alcança os vizinhos, e dois passos contam os caminhos de comprimento dois por meio de vizinhos comuns.

Para verificar seu entendimento, eleve a matriz de adjacência, conte as caminhadas fechadas de comprimento dois e leia uma entrada da matriz.

As potências da matriz de adjacência contam caminhadas, e seus traços contam as fechadas por meio dos autovalores.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva um exemplo numérico de cada uma antes de prosseguir. Escreva o primeiro passo de cada exemplo antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se um exemplo se recusar a se resolver, refaça-o com coeficientes menores e confira o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência significa um sinal ou uma ordem de operações, não uma aproximação.
