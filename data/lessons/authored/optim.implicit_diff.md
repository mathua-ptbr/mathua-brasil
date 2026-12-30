# Diferenciação implícita de camadas

Muitas camadas calculam sua saída resolvendo uma equação em vez de usar uma fórmula fixa. A diferenciação implícita deriva através dessa solução sem desenrolar o solucionador.

## O teorema da função implícita

Se a saída satisfaz uma equação com derivada não singular na saída, a derivada da saída em relação aos parâmetros existe e resolve um sistema linear. Esse sistema é construído a partir do mesmo jacobiano que o solucionador já fatora.

## A resolução adjunta

O gradiente de uma perda em relação aos parâmetros exige uma resolução linear com o jacobiano transposto. O custo equivale a um passo do solucionador, independentemente de quantas iterações a resolução direta levou.

## O caso do ponto fixo

Quando a camada produz um ponto fixo, a derivada é obtida diretamente da equação do ponto fixo. É isso que torna as camadas implícitas baratas e que faz sua memória ser independente da profundidade.

Para verificar seu entendimento, escreva a equação que define o problema, use o jacobiano transposto e derive a equação do ponto fixo.

A diferenciação implícita elimina o custo de memória do desenrolar e o substitui por uma resolução linear, que é o mesmo sistema que a passagem direta já resolve.
