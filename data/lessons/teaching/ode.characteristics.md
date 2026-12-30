# EDPs de Primeira Ordem e Características

**EDP de primeira ordem:** $a(x,y) u_x + b(x,y) u_y = c$, com **características** sendo as curvas $x(t), y(t)$ que satisfazem $dx/dt = a$ e $dy/dt = b$. Ao longo de uma característica, a EDP se reduz à EDO $du/dt = c$.

## Resolvido: percorrendo a equação de transporte

Resolva $u_t + 2 u_x = 0$ com $u(x, 0) = x^2$:
1. As características satisfazem $dx/dt = 2$, então $x - 2t$ é constante ao longo de cada uma delas.
2. Com $c = 0$, $du/dt = 0$ ao longo das características: $u$ é constante em cada reta $x - 2t = \text{const}$.
3. Volte até $t = 0$: $u(x, t) = (x - 2t)^2$. No ponto $(5, 1)$ isso dá $u = 9$.

Assim, a parábola inicial desliza para a direita com velocidade 2 sem se alterar; o transporte apenas desloca os dados ao longo das características.

## Resolvido: lendo as EDOs das características

Considere $3 u_x + u_y = 0$:
1. Escreva as EDOs das características $dx/3 = dy/1$: ao longo das características, $x - 3y$ é constante.
2. Com o lado direito nulo, $u$ é constante em cada característica, logo $u = f(x - 3y)$ para alguma $f$.
3. Verifique: $u_x = f'$, $u_y = -3f'$, e $3f' - 3f' = 0$.

Assim, $dx/a = dy/b$ encontra as curvas, e a constância de $u$ ao longo delas escreve a solução.

## Quando as características se cruzam

Se as características se intersectam, elas carregam dois valores de dados diferentes para um mesmo ponto e a solução se torna multivalente, formando uma onda de choque. Equações quase lineares, em que $u$ realimenta $a$ e $b$, curvam suas próprias características e são as produtoras usuais de choques.
