# Equações de Bernoulli

**Equação de Bernoulli:** Uma equação de primeira ordem da forma $y' + P(x)y = Q(x)y^n$ com $n$ diferente de 0 e de 1. A potência a torna não linear, mas a substituição $v = y^{1-n}$ a transforma em uma equação linear de primeira ordem.

## Um termo linear mais uma potência

Quando $n = 0$ a equação já é linear, e quando $n = 1$ os dois termos em $y$ se combinam em um só, de modo que os casos genuinamente não lineares são os demais expoentes. Dividir por $y^n$ e definir $v = y^{1-n}$ elimina a potência: a derivada $v'$ é um múltiplo de $y^{-n}y'$, que é exatamente a combinação fornecida pela equação.

## Resolvido: y' + y = y^2

1. Aqui $n = 2$, então defina $v = y^{1-2} = 1/y$.
2. Então $v' = -y'/y^2$, e dividir a equação por $y^2$ dá $-v' + v = 1$, isto é, $v' - v = -1$.
3. A equação linear tem fator integrante $e^{-x}$, então $v = 1 + Ce^x$ e $y = 1/(1 + Ce^x)$.

## Escolhendo a substituição

O expoente $1-n$ é a única potência que torna a equação transformada linear. Para $n = 2$ é $v = 1/y$; para $n = 3$ é $v = y^{-2}$; para $n = 1/2$ é $v = y^{1/2}$. Depois de resolver para $v$, substitua de volta e verifique que nenhuma divisão por zero foi introduzida.
