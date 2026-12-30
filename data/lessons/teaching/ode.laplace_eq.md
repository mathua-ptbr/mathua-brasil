# Equação de Laplace

**Equação de Laplace:** $\Delta u = u_{xx} + u_{yy} = 0$. As soluções são **harmônicas**: satisfazem a propriedade do valor médio, atingem seus máximos na fronteira e resolvem o problema de Dirichlet (valores prescritos na fronteira, harmônica no interior).

## Resolvido: verificando que u = xy é harmônica

Teste $u(x, y) = xy$:
1. Derive em relação a $x$ duas vezes: $u_x = y$, logo $u_{xx} = 0$.
2. Derive em relação a $y$ duas vezes: $u_y = x$, logo $u_{yy} = 0$.
3. Some: $\Delta u = 0 + 0 = 0$.

Portanto $xy$ é harmônica, enquanto $x^2 + y^2$ não é, pois $\Delta(x^2+y^2) = 2 + 2 = 4$.

## Resolvido: o centro é igual à média

Tome a função harmônica $u(x, y) = x^2 - y^2$ no disco de raio 2:
1. Calcule a média de $u$ sobre a circunferência: pontos opostos $(\pm a, \pm b)$ se cancelam, então a média é 0.
2. A propriedade do valor médio diz que $u$ no centro é igual a essa média: $u(0, 0) = 0$.
3. Verifique diretamente: $0^2 - 0^2 = 0$.

Assim, os valores no interior são determinados pelos valores ao redor; funções harmônicas não podem agir livremente.

## Os máximos ficam na fronteira

Uma função harmônica não constante nunca atinge seu máximo (nem seu mínimo) no interior do domínio; ambos ficam na fronteira. Esse é o princípio do máximo, e ele garante que o problema de Dirichlet é bem posto: os dados de fronteira $f$ se estendem para o interior de forma única até uma harmônica $u$.
