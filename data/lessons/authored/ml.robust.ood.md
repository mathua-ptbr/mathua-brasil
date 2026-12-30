# Detecção de dados fora da distribuição

A detecção de dados fora da distribuição sinaliza entradas que não pertencem à distribuição de treinamento. Uma pontuação resume o grau de estranheza, e um limiar transforma a pontuação em uma decisão.

## A pontuação

Uma pontuação de confiança, uma energia ou uma distância no espaço de características podem servir. A escolha determina quais entradas desconhecidas são detectáveis.

## O limiar

Um limiar equilibra alarmes falsos e detecções perdidas. Movê-lo altera ambas as taxas em direções opostas.

## A avaliação

A AUROC resume a ordenação em todos os limiares. Ela é invariante à taxa base de entradas desconhecidas.

Para verificar sua compreensão, escolha uma pontuação, mova o limiar e calcule a AUROC.

A detecção de dados fora da distribuição é um problema de ordenação com um limiar por cima.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva um exemplo numérico de cada uma antes de prosseguir. Escreva o primeiro passo de cada exemplo antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se um exemplo não se resolver, refaça-o com números menores e verifique o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência significa um sinal ou uma ordem de operações, não uma aproximação.
