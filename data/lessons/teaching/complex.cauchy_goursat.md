# Teorema de Cauchy-Goursat

**Cauchy-Goursat:** Se $f$ é analítica no interior e sobre um contorno fechado simples $C$, então $\oint_C f(z)\,dz=0$. A demonstração de Goursat precisa apenas da analiticidade, não da continuidade de $f'$; localmente $f$ tem então uma primitiva independente do caminho.

## Resolvido: a integral de z ao quadrado sobre um triângulo é zero

Integre $f(z)=z^2$ ao longo de qualquer triângulo $T$:
1. Tome a primitiva $F(z)=z^3/3$, válida em toda parte, pois $z^2$ é inteira.
2. Percorra as três arestas: os valores consecutivos nos extremos se telescopam e se cancelam.
3. Total 0: os valores inicial e final de $F$ coincidem.

Assim, funções inteiras têm integral zero ao longo de laços fechados; a analiticidade sobre e no interior do laço fornece a primitiva localmente.

## Resolvido: um sobre z quebra a conclusão

Integre $f(z)=1/z$ ao longo de $|z|=1$:
1. Verifique a hipótese: $f$ não é analítica em 0, que está no interior do círculo.
2. Calcule diretamente: a integral é $2\pi i \ne 0$.
3. Diagnostique: a singularidade interior invalida o teorema.

Portanto, a hipótese "analítica em todo o interior" é precisa: um polo interior muda a integral de 0 para $2\pi i$.

## Resolvido: bissecção de Goursat em um triângulo

Esboce por que apenas a analiticidade é necessária, para um triângulo $T$:
1. Divida $T$ em 4 subtriângulos congruentes; um deles, chame-o de $T_1$, carrega pelo menos um quarto da integral.
2. Repita: triângulos encaixados $T \supset T_1 \supset T_2 \supset \cdots$ encolhem para um ponto $z_0$ enquanto concentram a integral.
3. Linearize em $z_0$: a analiticidade faz $f$ ser quase linear ali, e funções lineares têm integral 0 sobre triângulos, comprimindo a integral a 0.

Assim, a subdivisão de Goursat elimina a hipótese de continuidade de $f'$: a analiticidade mais a geometria que encolhe já forçam a integral a se anular, o que então produz primitivas locais e diferenciabilidade infinita.
