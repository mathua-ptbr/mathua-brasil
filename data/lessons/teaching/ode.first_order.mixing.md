# Problemas de mistura

**Problema de mistura:** Um tanque de volume $V$ recebe salmoura a uma taxa $r$ com concentração $c$, e a solução bem misturada escoa à mesma taxa. A quantidade de sal $Q(t)$ satisfaz $Q' = rc - rQ/V$.

## Taxa de entrada menos taxa de saída

A entrada fornece sal a $rc$ quilogramas por minuto. A saída carrega a concentração atual $Q/V$, então remove sal a $rQ/V$. A diferença é a taxa de variação de $Q$, uma equação linear de primeira ordem com coeficientes constantes.

## Resolvido: um tanque de salmoura

1. Um tanque de 100 litros recebe 0,2 kg/L a 5 L/min e drena a 5 L/min.
2. A equação é $Q' = 1 - Q/20$.
3. A quantidade limite resolve $0 = 1 - Q/20$, então $Q = 20$ kg.

## A quantidade limite

No equilíbrio, a concentração no tanque é igual à concentração de entrada, então $Q = Vc$ independentemente da vazão. A solução se aproxima desse valor exponencialmente com constante de tempo $V/r$: uma vazão maior atinge o limite mais cedo, mas não altera o limite. Se as taxas de entrada e saída forem diferentes, o volume muda e a equação ganha um coeficiente que depende do tempo.
