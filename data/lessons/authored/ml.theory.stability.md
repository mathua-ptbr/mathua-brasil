# Estabilidade algorítmica

A estabilidade algorítmica limita a generalização pela variação da saída quando um ponto de treino é substituído. Ela evita completamente medidas de capacidade.

## Estabilidade de substituição de um ponto

Altere um ponto e compare as duas saídas. Uma pequena variação esperada implica uma pequena lacuna de generalização.

## O limitante

A lacuna é no máximo o dobro do parâmetro de estabilidade mais um termo de confiança. A regularização geralmente fornece a estabilidade.

## O atrativo

A estabilidade se aplica a qualquer algoritmo, inclusive aqueles com dimensão VC ilimitada. O preço é um limitante que pode ser frouxo na prática.

Para verificar seu entendimento, substitua um ponto, dobre o parâmetro e ignore a capacidade.

A estabilidade mede a sensibilidade a um único ponto de treino.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva uma instância numérica de cada uma antes de prosseguir. Escreva o primeiro passo de cada instância antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se uma instância se recusa a se resolver, refaça-a com números menores e verifique o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência significa um sinal ou uma ordem de operações, não uma aproximação.
