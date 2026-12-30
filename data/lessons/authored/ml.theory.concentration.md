# Desigualdades de concentração

As desigualdades de concentração limitam o quanto uma média se afasta de seu valor esperado. A desigualdade de Hoeffding exige variáveis limitadas, e a de Bernstein acrescenta um termo de variância.

## Hoeffding

O expoente é \(-2n\epsilon^2/(b-a)^2\) para variáveis em um intervalo de largura \(b-a\). Mais amostras reduzem o desvio exponencialmente.

## Chernoff

A forma multiplicativa limita uma soma em relação à sua média. Ela é mais precisa que a de Hoeffding para desvios pequenos.

## Uniões de eventos

Uma união sobre \(k\) eventos multiplica a probabilidade de falha por \(k\). O \(\log k\) extra aparece em toda cota de complexidade amostral.

Para verificar seu entendimento, defina a largura do intervalo, use a forma multiplicativa e conte os eventos.

A concentração transforma uma média em uma garantia.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva um exemplo numérico de cada uma antes de seguir adiante. Escreva o primeiro passo de cada exemplo antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se um exemplo não se resolver, refaça-o com números menores e confira o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência indica um sinal ou uma ordem de operações, não uma aproximação.
