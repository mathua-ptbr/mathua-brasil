# Equações de Cauchy-Riemann

**Equações de Cauchy-Riemann:** Escreva $f(z)=u(x,y)+iv(x,y)$ com $z=x+iy$. Se $f$ é diferenciável no sentido complexo em um ponto, então $u_x=v_y$ e $u_y=-v_x$ nesse ponto; com derivadas parciais contínuas, essas equações também são suficientes.

## Resolvido: z ao quadrado satisfaz as CR em todos os pontos

Teste $f(z)=z^2$ com $u=x^2-y^2$ e $v=2xy$:
1. Derive em $x$: $u_x=2x$ e $v_x=2y$.
2. Derive em $y$: $u_y=-2y$ e $v_y=2x$.
3. Compare: $u_x=2x=v_y$ e $u_y=-2y=-v_x$ em todos os pontos.

Assim, $z^2$ satisfaz as CR em todos os pontos e é inteira; os polinômios passam no teste porque suas partes real e imaginária estão combinadas em grau.

## Resolvido: o conjugado falha nas CR em todos os pontos

Teste $f(z)=\bar{z}$ com $u=x$ e $v=-y$:
1. Derive em $x$: $u_x=1$ e $v_x=0$.
2. Derive em $y$: $u_y=0$ e $v_y=-1$.
3. Compare: $u_x=1 \ne -1=v_y$, então a primeira equação já falha.

Assim, $\bar{z}$ não é analítica em nenhum ponto: a reflexão em relação ao eixo real inverte a orientação, o que nenhuma derivada complexa pode fazer.

## Resolvido: e elevado a z satisfaz as CR em todos os pontos

Teste $f(z)=e^z$ com $u=e^x\cos y$ e $v=e^x\sin y$:
1. Derive em $x$: $u_x=e^x\cos y$ e $v_x=e^x\sin y$.
2. Derive em $y$: $u_y=-e^x\sin y$ e $v_y=e^x\cos y$.
3. Compare: $u_x=v_y$ e $u_y=-v_x$ em todos os pontos.

Assim, $e^z$ é inteira: a exponencial se diferencia em $x$ enquanto a derivada em $y$ gira por meio do seno e do cosseno para coincidir.
