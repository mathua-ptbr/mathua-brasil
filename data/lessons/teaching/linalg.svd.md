# Decomposição em Valores Singulares

**SVD:** Qualquer $A$ real $= U\Sigma V^T$ com $U, V$ ortogonais e $\Sigma$ diagonal de valores singulares $\sigma_i \ge 0$. O posto é igual à contagem de valores não nulos; truncar fornece a melhor aproximação de posto baixo (Eckart-Young).

## Resolvido: posto a partir dos valores singulares 5, 2, 0

Conte os não nulos:
1. $\sigma = (5, 2, 0)$: dois não nulos.
2. Logo o posto é 2: o valor singular nulo marca uma direção morta.
3. A melhor aproximação de posto 1 mantém apenas $\sigma_1 = 5$.

Assim, o espectro de valores singulares revela o posto e a compressibilidade de imediato.

## Resolvido: maior valor singular a partir de A^TA

Dados os autovalores $9, 4, 0$ de $A^TA$:
1. $\sigma_i = \sqrt{\lambda_i}$: os valores singulares são as raízes dos autovalores.
2. Maior: $\sqrt{9} = 3$.
3. Logo $\sigma_{\max} = 3$: o maior fator de alongamento de $A$.

Assim, $A^TA$ converte questões de SVD em questões de autovalores de matrizes simétricas.

## Vetores

As colunas de $U$ são os vetores singulares à esquerda, as de $V$ são os à direita: $Av_i = \sigma_i u_i$. A decomposição alinha domínio e contradomínio ao longo de bases ortonormais correspondentes.
