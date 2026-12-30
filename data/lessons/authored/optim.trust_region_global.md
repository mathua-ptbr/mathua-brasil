# Convergência global do método de região de confiança

Um método de região de confiança é globalmente convergente porque todo passo aceito reduz a função objetivo ou deixa o raio encolhendo.

## O teste da razão

A razão compara a redução real com a redução prevista pelo modelo. Uma razão próxima de um aceita o passo e uma razão próxima de zero o rejeita.

## O raio

Um passo aceito pode aumentar o raio e um passo rejeitado o diminui. O raio, portanto, acompanha a região em que o modelo é confiável.

## Convergência global

Se o gradiente não se anulasse, o modelo preveria uma redução e um raio suficientemente pequeno a realizaria. Essa contradição força o gradiente a se anular no limite.

Para verificar seu entendimento, calcule a razão, reduza o raio e argumente por contradição.

A região de confiança é um modelo local com uma coleira, e é a coleira que a torna globalmente segura.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva um exemplo numérico de cada uma antes de prosseguir. Escreva o primeiro passo de cada exemplo antes de calcular o valor final, porque o corretor verifica o número, mas é o método que o próximo conceito pressupõe. Se um exemplo se recusar a se resolver, refaça-o com coeficientes menores e confira o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência indica um sinal ou uma ordem de operações, não uma aproximação.
