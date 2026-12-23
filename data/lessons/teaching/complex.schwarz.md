# Lema de Schwarz

**Lema de Schwarz:** Se $f$ é analítica no disco unitário $\mathbb D$ com $f(0)=0$ e $|f(z)| \le 1$, então $|f(z)| \le |z|$ e $|f'(0)| \le 1$. A igualdade em qualquer ponto não nulo força a rotação $f(z)=e^{i\theta}z$.

## Resolvido: z ao quadrado obedece à cota estritamente

Teste $f(z)=z^2$ em $\mathbb D$:
1. Verifique as hipóteses: $f$ é analítica, $f(0)=0$ e $|z^2| < 1$ no disco.
2. Compare: $|f(z)|=|z|^2 \le |z|$, pois $|z| < 1$.
3. Verifique a derivada: $f'(0)=0 \le 1$, estrita em ambos os casos.

Assim, aplicações típicas ficam estritamente dentro da cota; o lema limita o quão rápido uma aplicação limitada e normalizada pode crescer.

## Resolvido: rotações atingem a cota

Teste $f(z)=e^{i\theta}z$ em $\mathbb D$:
1. Verifique as hipóteses: analítica, $f(0)=0$, $|f(z)|=|z| \le 1$.
2. Compare: $|f(z)|=|z|$ exatamente, em todos os pontos.
3. Verifique a derivada: $|f'(0)|=|e^{i\theta}|=1$.

Assim, as rotações são o caso extremal: a igualdade em qualquer ponto não nulo força a aplicação a ser uma rotação, sem outras possibilidades.

## Resolvido: limitando uma aplicação deslocada via Schwarz-Pick

Limite $f(z)=(z-1/2)/(1-z/2)$ em $z=0$ usando a forma invariante:
1. Observe que $f$ é um automorfismo do disco com $f(1/2)=0$.
2. Aplique Schwarz-Pick com $z_1=0$ e $z_2=1/2$: ambos os lados se reduzem a $|f(0)| \le 1/2$.
3. Verifique: $f(0)=-1/2$, saturando a cota.

Assim, a forma invariante $|f(z_1)-f(z_2)|/|1-\overline{f(z_2)}f(z_1)| \le |z_1-z_2|/|1-\bar{z_2}z_1|$ controla toda aplicação analítica do disco em si mesmo, com os automorfismos $(z-a)/(1-\bar{a}z)$ como os extremos.
