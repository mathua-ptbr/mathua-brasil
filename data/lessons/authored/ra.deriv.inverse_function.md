# O teorema da função inversa

O teorema da função inversa diz que uma aplicação diferenciável com derivada invertível é localmente invertível, com inversa diferenciável.

## Invertibilidade local

Se \(f\) é continuamente diferenciável perto de \(a\) e \(f'(a) \ne 0\), então \(f\) aplica um pequeno intervalo em torno de \(a\) de forma injetora sobre um intervalo em torno de \(f(a)\). Para \(f(t) = t^3 + t\) em \(a = 1\) a derivada é 4, e perto de 2 a aplicação é invertível em um pequeno intervalo.

## A derivada da inversa

A inversa satisfaz \((f^{-1})'(b) = 1/f'(a)\) onde \(b = f(a)\). Aqui \(f(1) = 2\) e \(f'(1) = 4\), então a inversa tem derivada \(1/4\) em 2. Resolver \(x^3 + x = 2,1\) dá \(x \approx 1,0245\), e \((1,0245 - 1)/0,1 \approx 0,245\), o que confere com \(1/4\).

## Consequências globais

Se \(f'\) nunca se anula e \(f\) é própria, as inversas locais se colam em uma inversa global. A aplicação exponencial tem derivada \(e^t > 0\) em toda parte e é uma bijeção sobre os reais positivos, com inversa \(\ln\). O teorema é a razão pela qual o logaritmo é diferenciável com derivada \(1/b\).

O teorema transforma uma derivada não nula em uma mudança de coordenadas local, e um argumento de colagem leva o enunciado local a todo o domínio.
