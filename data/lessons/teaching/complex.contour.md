# Integração de Contorno

**Integral de contorno:** A integral $\int_C f(z)\,dz$ percorre uma curva $C$ no plano. Para $f$ analítica em um domínio simplesmente conexo, toda integral em laço fechado é 0; caso contrário, o teorema dos resíduos a converte em $2\pi i$ vezes os resíduos envolvidos.

## Resolvido: integral de um sobre z ao redor da circunferência unitária

Calcule $\oint_{|z|=1} dz/z$ pela parametrização $z=e^{it}$:
1. Substitua: $dz=i e^{it}\,dt$, logo $dz/z=i\,dt$.
2. Integre $t$ de 0 a $2\pi$: a integral é $2\pi i$.
3. Confira com os resíduos: um polo interior de resíduo 1 dá $2\pi i \cdot 1$.

Assim, o cálculo direto concorda com o teorema dos resíduos; deformar o laço sem cruzar o polo mantém o mesmo valor.

## Resolvido: integral de um sobre z ao quadrado é zero

Calcule $\oint_{|z|=1} dz/z^2$ do mesmo modo:
1. Substitua: $dz/z^2=i e^{-it}\,dt$.
2. Integre $t$ de 0 a $2\pi$: $e^{-it}$ tem média 0.
3. Confira com os resíduos: $a_{-1}=0$ no polo duplo, então o teorema dá 0.

Assim, nem toda singularidade contribui: $1/z^2$ tem primitiva $-1/z$ fora de 0, e laços fechados de derivadas integram a 0.

## Resolvido: cota ML para z ao quadrado na circunferência unitária

Limite $\oint_{|z|=1} z^2\,dz$ sem calculá-la:
1. Tome o supremo: $|z^2|=1$ em $|z|=1$, logo $M=1$.
2. Meça o laço: a circunferência unitária tem comprimento $L=2\pi$.
3. Multiplique: a integral é, em módulo, no máximo $M \cdot L=2\pi$ (ela é exatamente 0).

Assim, a estimativa ML $|\oint_C f| \le M \cdot L$ dá um teto rápido: o supremo de $|f|$ vezes o comprimento do caminho.
