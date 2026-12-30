# Envenenamento de dados

O envenenamento de dados corrompe os dados de treinamento para que o modelo aprendido se comporte de forma inadequada. O atacante controla uma fração do conjunto de treinamento, e não a entrada no momento do teste.

## A fração de envenenamento

Se um atacante controla \(k\) de \(n\) pontos de treinamento, a fração é \(k/n\). As defesas frequentemente limitam essa fração explicitamente.

## A influência

As funções de influência estimam como um ponto de treinamento altera uma previsão. Uma influência grande marca um ponto que vale a pena auditar.

## O alvo

Um ataque pode visar a disponibilidade, degradando a acurácia global. Um ataque direcionado, em vez disso, altera uma previsão escolhida.

Para verificar seu entendimento, conte os pontos controlados, estime a influência e degrade a acurácia.

O envenenamento ataca o conjunto de treinamento, então o modelo aprende a coisa errada.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva um exemplo numérico de cada uma antes de prosseguir. Escreva o primeiro passo de cada exemplo antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se um exemplo não se resolver, refaça-o com números menores e confira o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência significa um sinal ou uma ordem de operações, não uma aproximação.
