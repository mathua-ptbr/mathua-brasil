# Método de Newton e propagação de erros

## Método de Newton

O método de Newton aproxima uma raiz de uma função diferenciável \(f\) seguindo retas tangentes até o eixo \(x\). A partir de um palpite \(x_{n}\), a reta tangente em \((x_{n}, f(x_{n}))\) encontra o eixo em

\[x_{n+1} = x_{n} - \frac{f(x_{n})}{f'(x_{n})}\]

desde que \(f'(x_{n}) \neq 0\). Cada passo é a raiz da linearização de \(f\) em \(x_{n}\), de modo que, perto de uma raiz simples, as aproximações convergem quadraticamente: o número de dígitos corretos praticamente dobra a cada passo.

### Exemplo

Para \(f(x) = x^{2} - 2\) começando em \(x_{0} = 1\): \(x_{1} = 1 - (1-2)/2 = 1,5\), depois \(x_{2} = 1,5 - (2,25-2)/3 \approx 1,4167\), já próximo de \(\sqrt{2}\).

O método falha quando \(f'(x_{n}) = 0\), quando o palpite está longe de qualquer raiz ou quando as iteradas entram em ciclo em vez de se estabilizar.

## Propagação de erros com diferenciais

Um erro de medição \(\Delta x\) na entrada se propaga por \(y = f(x)\) como

\[\Delta y \approx f'(x)\,\Delta x\]

que é o diferencial \(dy = f'(x)\,dx\) calculado no valor do erro. A derivada atua como fator de amplificação: funções com inclinação acentuada ampliam os erros de entrada, funções com inclinação suave os reduzem.

### Exemplo

Para \(y = x^{2}\) medido em \(x = 3 \pm 0,1\): \(\Delta y \approx 2\cdot 3 \cdot 0,1 = 0,6\), logo \(y = 9 \pm 0,6\). Para \(y = \sqrt{x}\) em \(x = 100 \pm 1\): \(\Delta y \approx 1/(2\sqrt{100}) = 0,05\), logo \(y = 10 \pm 0,05\).
