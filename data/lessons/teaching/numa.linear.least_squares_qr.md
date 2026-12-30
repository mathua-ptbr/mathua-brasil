# Mínimos quadrados por QR

**Mínimos quadrados por QR:** fatorar a matriz de planejamento em um fator ortogonal e um fator triangular superior e, em seguida, resolver um sistema triangular, evitando o quadrado do número de condição.

## Uma rota ortogonal para o ajuste

As equações normais resolvem mínimos quadrados, mas elevam ao quadrado o número de condição da matriz de planejamento, de modo que perdem precisão em problemas mal condicionados. Fatorar a matriz em um fator ortogonal e um fator triangular superior permite descartar a parte ortogonal, deixando um sistema triangular do mesmo tamanho. As transformações ortogonais preservam comprimentos, portanto não amplificam o erro de arredondamento.

## Resolvido: o sistema triangular

Após a fatoração, o problema de mínimos quadrados se reduz a um sistema triangular superior nos coeficientes. Resolvê-lo por substituição regressiva fornece o mesmo ajuste que as equações normais descrevem, mas calculado sem nunca formar o produto da matriz com sua transposta. O resíduo é lido a partir da parte descartada do lado direito transformado.

## Por que é preferível

QR é o método recomendado sempre que a matriz de planejamento pode estar mal condicionada, porque evita a perda de um fator de dois no número de condição que as equações normais introduzem. As reflexões de Householder fazem o zeramento de forma estável, e o pivoteamento pode ser adicionado para lidar com deficiência de posto, descartando as colunas insignificantes. O custo extra em relação às equações normais é modesto.
