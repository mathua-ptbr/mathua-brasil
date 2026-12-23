# Potências de números complexos

Elevar um número complexo a uma potência de expoente natural é uma multiplicação repetida, e a multiplicação repetida de \(i\) tem um período: \(i, -1, -i, 1\) e depois volta a \(i\).

## O ciclo de i

As potências de \(i\) se repetem com período quatro, então \(i^n\) depende apenas do resto da divisão de \(n\) por quatro. Com resto 0 o valor é 1, com resto 1 é \(i\), com resto 2 é \(-1\) e com resto 3 é \(-i\).

Assim, \(i^{23} = i^{20} \cdot i^{3} = (i^4)^5 \cdot i^3 = -i\). A redução é todo o método; não é necessária nenhuma multiplicação além do resto.

## Elevar uma expressão ao quadrado

Elevar \(a + bi\) ao quadrado significa multiplicá-lo por ele mesmo: \((a+bi)^2 = a^2 + 2abi + b^2 i^2 = a^2 - b^2 + 2abi\). O termo cruzado dobra e o \(i^2\) contribui com o sinal negativo que mistura as partes.

Para \(2 + 3i\): \(a = 2\) e \(b = 3\), então a parte real é \(4 - 9 = -5\) e a parte imaginária é \(2 \cdot 2 \cdot 3 = 12\). O quadrado é \(-5 + 12i\).

## Além dos quadrados

Potências maiores seguem o teorema binomial, e o mesmo colapso acontece: todo \(i^2\) se torna \(-1\), então o resultado é novamente uma parte real mais uma parte imaginária. Para potências grandes, a forma polar é mais rápida, pois \((r(\cos\theta + i\sin\theta))^n = r^n(\cos n\theta + i\sin n\theta)\).

Uma verificação útil é que as potências de um número com módulo maior que um crescem em módulo, e as potências de um número sobre a circunferência unitária permanecem nela. Um quadrado que sai da circunferência unitária quando o número original não estava nela é um erro de cálculo.
