# O Número de Condição

**Número de condição:** Para uma matriz invertível, o número de condição é $\kappa(A) = \sigma_{\max}/\sigma_{\min}$, a razão entre o maior valor singular e o menor. Ele mede o quanto a matriz pode esticar uma direção em relação a outra.

## O quanto uma matriz pode esticar

Os valores singulares são os comprimentos dos semieixos da imagem da bola unitária. Um número de condição próximo de 1 significa que a matriz distorce todas as direções de forma aproximadamente igual; um número de condição grande significa que algumas direções são esticadas muito mais do que outras, de modo que a matriz está próxima de ser singular.

## Resolvido: números de condição a partir dos valores singulares

1. Valores singulares 10 e 2 dão $\kappa = 10/2 = 5$.
2. Valores singulares 5 e 0,5 dão $\kappa = 5/0,5 = 10$.
3. Valores singulares iguais 9 e 9 dão $\kappa = 1$, o melhor condicionamento possível.

## Por que o condicionamento importa

Resolver $Ax = b$ pode amplificar erros aproximadamente pelo número de condição: um erro relativo em $b$ pode produzir um erro relativo até $\kappa$ vezes maior em $x$. Um número de condição grande significa que dígitos são perdidos, de modo que a resposta é sensível a arredondamentos e ruído de medição. É por isso que a SVD é usada para diagnosticar um sistema quase singular antes de resolvê-lo.
