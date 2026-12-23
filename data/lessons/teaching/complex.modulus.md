# Módulo de um Número Complexo

**Módulo:** Para $z=a+bi$, o módulo é $|z|=\sqrt{a^2+b^2}$, a distância de $z$ até a origem. Ele satisfaz $|z|^2=z\bar{z}$.

## Resolvido: módulo de 3+4i

Calcule $|3+4i|$:
1. Eleve as partes ao quadrado: $a^2=9$ e $b^2=16$.
2. Some: $|z|^2=9+16=25$.
3. Extraia a raiz: $|z|=\sqrt{25}=5$.

Assim, o módulo é a distância euclidiana comum: $|a+bi|$ é a hipotenusa do triângulo retângulo cujos catetos medem $|a|$ e $|b|$.

## Resolvido: módulo ao quadrado pelo conjugado

Verifique $|z|^2=z\bar{z}$ para $z=3+4i$:
1. Forme o conjugado: $\bar{z}=3-4i$.
2. Multiplique: $z\bar{z}=(3+4i)(3-4i)=9+12i-12i+16=25$.
3. Compare com $|z|^2=25$ do cálculo anterior; eles coincidem.

Portanto, $|z|^2=z\bar{z}$ em geral: os termos cruzados se cancelam, restando $a^2+b^2$.

## Resolvido: desigualdade triangular com dois vetores

Teste $|z+w| \le |z|+|w|$ com $z=3+4i$ e $w=5+12i$:
1. Leia os módulos: $|z|=5$ e $|w|=13$, logo $|z|+|w|=18$.
2. Some: $z+w=8+16i$.
3. Calcule o módulo: $|z+w|=\sqrt{64+256}=\sqrt{320}$, e $\sqrt{320} < 18$, pois $18^2=324$.

Assim, $|z+w| \le |z|+|w|$ vale aqui; em geral, o caminho direto nunca excede o desvio passando por $w$.
