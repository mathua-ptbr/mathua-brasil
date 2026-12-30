# Problemas de Valor de Contorno

**PVC:** uma EDO $y'' = f(x, y, y')$ com condições fixadas em dois pontos, $y(a) = \alpha$ e $y(b) = \beta$, ao contrário de um PVI, que prescreve $y$ e $y'$ em um único ponto. Um PVC pode não ter solução, ter uma ou ter infinitas.

## Resolvido: fixando y'' = 0

Resolva $y'' = 0$ com $y(0) = 0$ e $y(1) = 3$:
1. Integre duas vezes: $y' = C$, depois $y = Cx + D$.
2. Aplique $y(0) = 0$: $D = 0$, então $y = Cx$.
3. Aplique $y(1) = 3$: $C = 3$, então $y = 3x$.

Assim, este PVC tem exatamente uma solução, $y = 3x$, a reta que passa pelos dois pontos fixados.

## Resolvido: mesma EDO, fixações diferentes

Mantenha $y'' = 0$, mas mude as fixações para $y(0) = 1$ e $y(1) = 1$:
1. Novamente $y = Cx + D$ a partir das duas integrações.
2. Agora $y(0) = 1$ dá $D = 1$, então $y = Cx + 1$.
3. Em seguida, $y(1) = 1$ dá $C + 1 = 1$, então $C = 0$ e $y = 1$.

Assim, a função constante $y = 1$ é a solução única, e as fixações sozinhas a selecionam de toda a família $Cx + D$.

## O PVI sempre responde, o PVC às vezes

Picard garante que um PVI tem exatamente uma solução local, mas um PVC pode ter zero, uma ou infinitas soluções; a ressonância ($y'' + \pi^2 y = 0$ com $y(0) = y(1) = 0$) admite toda uma reta de soluções. O método do tiro transforma um PVC em PVI repetidos que se aproximam da fixação distante, enquanto as funções de Green e a alternativa de Fredholm estabelecem exatamente quando existe solução.
