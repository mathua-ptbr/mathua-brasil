# Séries geométricas complexas

A série \(1 + r + r^2 + \cdots\) converge exatamente quando \(|r| < 1\), e então sua soma é \(\frac{1}{1-r}\). Razões complexas não são diferentes: o teste de convergência é sobre o módulo, e a soma é obtida pela mesma álgebra do caso real.

## Convergência pelo módulo

As somas parciais são \(\frac{1 - r^{n+1}}{1-r}\), e \(r^{n+1}\to 0\) exatamente quando \(|r| < 1\). Isso é uma afirmação sobre a distância até a origem, então uma razão complexa de módulo um meio converge mesmo girando a cada passo.

Para \(r = i/2\) o módulo é \(1/2 < 1\), então a série converge, e a soma é um número complexo em vez de um número real.

## A fórmula da soma

A fórmula \(S = \frac{1}{1-r}\) é válida para \(r\) complexo com \(|r|<1\), e é a continuação analítica da identidade polinomial \(1 + r + \cdots + r^n = \frac{1-r^{n+1}}{1-r}\).

Para \(r = i/2\): \(1 - r = 1 - i/2\), e a soma é \(\frac{1}{1 - i/2} = \frac{2}{2 - i}\).

## Dividindo pelo conjugado

Para escrever a soma como \(a + bi\), multiplique o numerador e o denominador pelo conjugado do denominador: \(\frac{2(2+i)}{(2-i)(2+i)} = \frac{4 + 2i}{5} = \frac{4}{5} + \frac{2}{5}i\).

O denominador é o módulo ao quadrado de \(1-r\), que nunca é zero quando \(|r|<1\). A resposta tem partes racionais sempre que \(r\) tem, e é por isso que essas questões são exatas em vez de aproximadas.
