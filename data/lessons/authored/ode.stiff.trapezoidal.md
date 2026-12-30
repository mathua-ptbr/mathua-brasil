# A regra do trapézio

A regra do trapézio calcula a média da derivada nos dois extremos de um passo. É de segunda ordem e A-estável, mas não é L-estável, portanto pode deixar uma oscilação visível em um modo muito rígido.

## A fórmula

O novo valor é igual ao valor antigo mais metade do passo vezes a soma das derivadas antiga e nova. A derivada nova torna a fórmula implícita, então cada passo exige uma resolução.

## Função de estabilidade

No problema de teste escalar, a função é uma razão de dois fatores lineares. Seu módulo é no máximo um em todo o semiplano esquerdo, o que constitui a prova de A-estabilidade.

## Comportamento no infinito

A razão tende a menos um, e não a zero. Um modo muito rígido, portanto, troca de sinal a cada passo e decai apenas lentamente, o que é a oscilação que os métodos L-estáveis evitam.

Para verificar seu entendimento, escreva a média das duas derivadas, aplique o problema de teste e tome o limite.

A regra do trapézio é o exemplo padrão de um método que é estável sem ser suficientemente amortecido.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva um exemplo numérico de cada uma antes de prosseguir. Escreva o primeiro passo de cada exemplo antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se um exemplo se recusar a convergir, refaça-o com coeficientes menores e confira o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência indica um sinal ou uma ordem de operações, não uma aproximação.
