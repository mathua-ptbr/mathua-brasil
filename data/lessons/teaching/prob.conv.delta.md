# O Método Delta

**Método delta:** quando a média amostral é assintoticamente normal, uma transformação diferenciável dela também é assintoticamente normal, com variância igual ao quadrado da derivada vezes a variância original.

## A expansão de primeira ordem

Expandir a transformação em série de Taylor em torno da média verdadeira fornece o valor transformado como a transformação da média mais a derivada vezes o erro pequeno, até a primeira ordem. O erro é assintoticamente normal, então uma função linear dele também é. A derivada, portanto, escala a variância assintótica pelo seu quadrado.

## Exemplo resolvido: o quadrado

A média amostral tem média dois e variância um, e a transformação é o quadrado. A derivada em dois é quatro, então a variância assintótica do quadrado é a derivada ao quadrado, dezesseis. Elevar ao quadrado uma média ruidosa amplifica sua dispersão pelo quadrado da inclinação, que é todo o conteúdo do método.

## Quando se aplica

A transformação deve ser diferenciável na média com derivada não nula. Se a derivada se anula, o termo linear desaparece e o termo de segunda ordem domina, de modo que uma lei de limite diferente é necessária. O método é uma ferramenta de primeira ordem, e suas hipóteses são exatamente as que fazem o termo de primeira ordem ser o dominante.
