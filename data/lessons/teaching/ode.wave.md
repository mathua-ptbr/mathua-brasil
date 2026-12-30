# Equação da Onda e Solução de d'Alembert

**Equação da onda:** $u_{tt} = c^2 u_{xx}$, hiperbólica, velocidade de propagação finita $c$. **d'Alembert:** $u(x,t) = f(x-ct) + g(x+ct)$, uma onda que viaja para a direita mais uma que viaja para a esquerda, determinadas pelos dados iniciais.

## Resolvido: d'Alembert com uma parábola

Tome $c = 2$, $u(x, 0) = x^2$, $u_t(x, 0) = 0$:
1. Velocidade inicial nula divide os dados igualmente: $u(x,t) = ((x-2t)^2 + (x+2t)^2)/2$.
2. Calcule em $(3, 1)$: $(1^2 + 5^2)/2 = 13$.
3. Expanda para verificar a forma: $u = x^2 + 4t^2$, a parábola se desloca rigidamente, sem espalhamento.

Assim, as perturbações mantêm sua forma e apenas se transladam; ao contrário do calor, nada se suaviza.

## Resolvido: domínio de dependência

Para a mesma onda ($c = 2$), o que determina $u(3, 1)$?
1. As características que passam por $(3, 1)$ são $x \pm 2t = \text{const}$: $3 - 2 = 1$ e $3 + 2 = 5$.
2. Logo, $u(3, 1)$ lê os dados iniciais apenas em $[1, 5]$.
3. Mude $f$ fora de $[1, 5]$ e $u(3, 1)$ nunca percebe.

Assim, cada ponto ouve exatamente o intervalo $[x - ct, x + ct]$, velocidade finita, frentes bem definidas.

## A energia viaja junto

A energia $\int (u_t^2 + c^2 u_x^2) dx$ é conservada: as ondas a carregam ao longo das características sem perda. Hiperbólica significa sinais, parabólica significa espalhamento, elíptica significa equilíbrio; a equação da onda é o caso dos sinais.
