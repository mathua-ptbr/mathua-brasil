# Funções Harmônicas e Valor Médio

**Harmônica:** $u(x,y)$ é harmônica se $\Delta u=u_{xx}+u_{yy}=0$. As partes real e imaginária de qualquer $f=u+iv$ analítica são harmônicas pelas equações de Cauchy-Riemann; em um domínio simplesmente conexo, toda $u$ harmônica tem uma conjugada $v$ que torna $u+iv$ analítica.

## Resolvido: x ao quadrado menos y ao quadrado é harmônica

Teste $u=x^2-y^2$:
1. Derive duas vezes em $x$: $u_x=2x$, então $u_{xx}=2$.
2. Derive duas vezes em $y$: $u_y=-2y$, então $u_{yy}=-2$.
3. Some: $\Delta u=2+(-2)=0$.

Logo $u$ é harmônica; ela é $\operatorname{Re} z^2$, e de fato a parte real de toda função analítica passa no teste do laplaciano.

## Resolvido: recuperando a conjugada de x ao quadrado menos y ao quadrado

Encontre $v$ tal que $u+iv$ seja analítica para $u=x^2-y^2$:
1. Use $v_x=-u_y$: aqui $u_y=-2y$, então $v_x=2y$, o que dá $v=2xy+h(y)$.
2. Use $v_y=u_x$: aqui $u_x=2x$, e $v_y=2x+h'(y)$, então $h'(y)=0$.
3. Tome $h=0$: a conjugada é $v=2xy$, e $u+iv=z^2$.

Assim, as conjugadas harmônicas vêm da integração das equações de Cauchy-Riemann: as duas equações determinam $v$ a menos de uma constante aditiva.

## Resolvido: valor médio em x ao quadrado menos y ao quadrado

Média de $u=x^2-y^2$ sobre a circunferência de raio $r$ em torno da origem:
1. Parametrize: $x=r\cos t$, $y=r\sin t$, então $u=r^2(\cos^2 t-\sin^2 t)=r^2\cos 2t$.
2. Faça a média de $t$ de 0 a $2\pi$: $\cos 2t$ tem média 0.
3. Compare com o centro: $u(0,0)=0$, coincidindo com a média.

Assim, funções harmônicas satisfazem a propriedade do valor médio: $u(a)$ é igual à média de $u$ sobre qualquer circunferência ao seu redor, o que também força funções harmônicas não constantes a assumir máximos apenas na fronteira.
