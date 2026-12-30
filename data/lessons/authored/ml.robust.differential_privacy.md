# Privacidade diferencial

A privacidade diferencial limita o quanto um único registro pode alterar a distribuição de saída. O limite é uma razão de probabilidades controlada por um parâmetro de privacidade.

## A definição

Conjuntos de dados vizinhos devem produzir saídas cujas probabilidades difiram por, no máximo, um fator \(e^\epsilon\). Quanto menor o \(\epsilon\), mais forte é a privacidade.

## O mecanismo de Laplace

O ruído escalado pela sensibilidade sobre \(\epsilon\) fornece privacidade diferencial \(\epsilon\). A sensibilidade é a maior mudança que um único registro pode causar.

## Composição

Executar \(k\) mecanismos com parâmetros \(\epsilon_i\) custa, no máximo, a soma deles. A composição é o motivo pelo qual os orçamentos de privacidade são gastos com cuidado.

Para verificar sua compreensão, compare vizinhos, calcule a sensibilidade e some os orçamentos.

A privacidade diferencial é uma garantia de pior caso por registro.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva uma instância numérica de cada uma antes de prosseguir. Escreva o primeiro passo de cada instância antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se uma instância não se resolver, refaça-a com números menores e verifique o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência indica um sinal ou uma ordem de operações, não uma aproximação.
