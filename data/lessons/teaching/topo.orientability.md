# Orientabilidade de Variedades

**Variedade orientável:** Uma variedade com uma escolha consistente de orientação local, equivalentemente um atlas cujas aplicações de transição têm todas jacobiano positivo. $S^2$, $T^2$ e $\mathbb{R}^n$ são orientáveis; a faixa de Möbius e a garrafa de Klein não são.

## Resolvido: a esfera é orientável

Oriente $S^2$ pelo seu campo de normais exteriores:

1. Em cada ponto $p$ tome a normal unitária exterior $n(p)$, variando continuamente com $p$.
2. A normal escolhe um dos dois lados locais de forma consistente entre cartas sobrepostas.
3. Todas as aplicações de transição preservam essa escolha, logo o atlas é orientado.

Assim $S^2$ é orientável: um campo de normais contínuo global é uma orientação global.

## Resolvido: a faixa de Möbius não é

Acompanhe a orientação ao longo do círculo central da faixa de Möbius:

1. Comece com um pequeno referencial orientado em um ponto do círculo central.
2. Deslize o referencial uma vez ao redor do círculo; a meia-torção o espelha.
3. O referencial retorna invertido, logo não existe escolha global consistente.

Assim a faixa de Möbius é não orientável: uma volta inverte a orientação, e sua cobertura dupla é o cilindro orientável.

## Resolvido: o teste de orientabilidade

Decida a orientabilidade de uma superfície na prática:

1. Procure uma faixa de Möbius mergulhada: encontrar uma prova a não orientabilidade.
2. Equivalentemente, calcule a primeira classe de Stiefel-Whitney $w_1$; ela se anula exatamente para fibrados orientáveis.
3. O toro não contém nenhuma faixa de Möbius e tem $w_1=0$, logo $T^2$ é orientável.

Assim a orientabilidade é detectada por laços: os laços que invertem a orientação são a obstrução.
