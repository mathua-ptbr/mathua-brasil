# Resíduos e o Teorema dos Resíduos

**Resíduo:** Para $f$ com uma singularidade isolada em $z_0$, $\operatorname{Res}(f,z_0)$ é o coeficiente $a_{-1}$ de $(z-z_0)^{-1}$ em sua expansão de Laurent. O teorema dos resíduos diz que $\oint_C f(z)\,dz=2\pi i$ vezes a soma dos resíduos no interior de $C$.

## Resolvido: resíduo de um sobre z

Encontre $\operatorname{Res}(1/z,0)$:
1. Escreva a série de Laurent em 0: $f(z)=z^{-1}$ já é uma expansão de Laurent.
2. Leia o coeficiente de $z^{-1}$: é $a_{-1}=1$.
3. Conclua $\operatorname{Res}(f,0)=1$.

Assim, um polo simples mostra seu resíduo diretamente: para $f=g/h$ com um zero simples de $h$ em $z_0$, $\operatorname{Res}(f,z_0)=g(z_0)/h'(z_0)$.

## Resolvido: resíduo de um sobre z ao quadrado

Encontre $\operatorname{Res}(1/z^2,0)$:
1. Escreva a série de Laurent em 0: $f(z)=z^{-2}+0 \cdot z^{-1}$.
2. Leia o coeficiente de $z^{-1}$: é $a_{-1}=0$.
3. Conclua $\operatorname{Res}(f,0)=0$, logo $\oint_{|z|=1} dz/z^2=0$.

Assim, polos de ordem superior podem esconder um resíduo nulo: apenas o coeficiente de $z^{-1}$ sobrevive à integração, pois todas as outras potências têm primitiva.

## Resolvido: fechando o contorno em um sobre z

Calcule $\oint_{|z|=1} dz/z$ por resíduos:
1. Liste as singularidades interiores: um polo simples em 0 com resíduo 1.
2. Some os resíduos: o total é 1.
3. Multiplique por $2\pi i$: a integral é $2\pi i \cdot 1=2\pi i$.

Assim, a integração de contorno se torna álgebra: some os resíduos envolvidos e multiplique por $2\pi i$.
