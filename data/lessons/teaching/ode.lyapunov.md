# Funções de Lyapunov

**Função de Lyapunov:** $V$ com $V(x) > 0$ para $x \neq 0$ e $V(0) = 0$, cuja derivada ao longo das trajetórias satisfaz $dV/dt < 0$. Então o equilíbrio é assintoticamente estável, provado sem resolver a EDO (o método direto).

## Resolvido: V = x^2 para x' = -3x

Tome $V(x) = x^2$:
1. $V > 0$ longe de zero e $V(0) = 0$: candidata válida.
2. Regra da cadeia: $dV/dt = 2x \cdot (-3x) = -6x^2$.
3. Em $x = 2$ isso dá $-24 < 0$; de fato, $dV/dt < 0$ para todo $x$ não nulo.

Assim, $V$ decresce ao longo de cada trajetória e 0 é assintoticamente estável, sem precisar de fórmula para $x(t)$.

## Resolvido: estável, mas não assintótico

Tome $x' = 0$ com a mesma $V(x) = x^2$:
1. $V > 0$ longe de zero, $V(0) = 0$: ainda uma candidata válida.
2. Mas $dV/dt = 2x \cdot 0 = 0$ em toda parte, nunca estritamente negativa.
3. As trajetórias congelam onde começam: o que está próximo permanece próximo (estável), nada converge (não assintoticamente estável).

Portanto, $dV/dt \le 0$ não estrita garante apenas estabilidade; a negatividade estrita garante a convergência.

## Estabilidade sem resolver

LaSalle estende o método para $dV/dt \le 0$ por meio de conjuntos invariantes, e a recíproca também vale: todo equilíbrio assintoticamente estável possui alguma função de Lyapunov. Um decaimento do tipo energia certifica a estabilidade.
