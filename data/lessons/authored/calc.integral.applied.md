# Aplicações da Integral Definida

## Trabalho de uma força variável

Quando uma força \(F(x)\) atua ao longo do eixo \(x\) de \(x = a\) a \(x = b\), o trabalho realizado é

\[W = \int_{a}^{b} F(x)\,dx\]

Para uma força constante, isso se reduz a \(W = F\cdot d\). Uma mola com força dada pela lei de Hooke \(F(x) = kx\), esticada de 0 a \(L\), armazena o trabalho \(W = kL^{2}/2\).

### Exemplo

\(F(x) = 2x\) de 0 a 3: \(W = \int_{0}^{3} 2x\,dx = 9\) joules.

## Centro de massa

Uma haste fina em \([a,b]\) com densidade \(\rho(x)\) tem massa total \(M = \int_{a}^{b}\rho(x)\,dx\) e centro de massa

\[\bar{x} = \frac{1}{M}\int_{a}^{b} x\,\rho(x)\,dx\]

Para densidade uniforme, o centro é o ponto médio. Regiões mais densas puxam \(\bar{x}\) para si: para \(\rho(x) = x\) em \([0,1]\), \(M = 1/2\) e \(\bar{x} = 2/3\).

## Superfície de revolução

Girar \(y = f(x) \geq 0\) em torno do eixo \(x\) varre faixas de raio \(f(x)\) e largura inclinada \(\sqrt{1+(f')^{2}}\,dx\):

\[S = 2\pi\int_{a}^{b} f(x)\sqrt{1+(f'(x))^{2}}\,dx\]

O fator \(2\pi f(x)\) é o comprimento da circunferência; a raiz quadrada corrige a inclinação. Girar uma semicircunferência de raio \(r\) recupera \(S = 4\pi r^{2}\).
