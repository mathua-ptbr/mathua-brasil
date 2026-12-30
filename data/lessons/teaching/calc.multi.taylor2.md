# Aproximação de Taylor de Segunda Ordem

**Aproximação de Taylor de segunda ordem:** Em um ponto $p$, o modelo quadrático de $f$ é
$$ f(p + d) \approx f(p) + \nabla f(p)\cdot d + \frac12 d^T H_f(p) d, $$
onde $d = (dx, dy)$ e $H$ é a matriz hessiana das derivadas parciais de segunda ordem. Os dois primeiros termos formam o plano tangente; o último acrescenta a curvatura.

## Do plano tangente ao modelo quadrático

O gradiente fornece o termo linear e a matriz hessiana fornece a correção quadrática. Em componentes, a correção é $\frac12(f_{xx} dx^2 + 2 f_{xy} dx\,dy + f_{yy} dy^2)$. Em um ponto crítico o gradiente se anula, de modo que apenas a matriz hessiana decide se o ponto é um mínimo, um máximo ou uma sela.

## Resolvido: uma expansão quadrática

1. No ponto de expansão, $f = 5$, $f_x = 2$, $f_y = 4$, $f_{xx} = 2$, $f_{xy} = 0$ e $f_{yy} = 2$.
2. Para $dx = dy = 0,1$, o termo linear é $0,2 + 0,4 = 0,6$.
3. O termo da matriz hessiana é $\frac12(0,02 + 0 + 0,02) = 0,02$, de modo que o modelo fornece 5,62.

## A matriz hessiana decide a forma

A aproximação é exata para uma função quadrática; para uma função suave geral, é o melhor ajuste quadrático no ponto. Seu erro é de terceira ordem no passo, portanto é confiável apenas para $d$ pequeno. O sinal definido da matriz hessiana classifica o ponto crítico: definida positiva é um mínimo local, definida negativa é um máximo local, indefinida é uma sela.
