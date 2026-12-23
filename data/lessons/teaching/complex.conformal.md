# Transformações Conformes

**Conforme:** Uma função analítica $f$ com $f'(z_0) \ne 0$ preserva ângulos e orientação em $z_0$. Onde a derivada se anula, a transformação dobra os ângulos; as transformações de Möbius são conformes em toda a esfera.

## Resolvido: e elevado a z é conforme em toda parte

Verifique $f(z)=e^z$:
1. Derive: $f'(z)=e^z$.
2. Teste os zeros: $|e^z|=e^x > 0$ para todo $z$, então $f'$ nunca se anula.
3. Conclua que $f$ é conforme em todo ponto: retas verticais viram círculos e retas horizontais viram semirretas, encontrando-se nos mesmos ângulos.

Portanto, derivada não nula é todo o teste: analítica mais $f' \ne 0$ preserva os ângulos entre curvas.

## Resolvido: z ao quadrado dobra os ângulos na origem

Acompanhe duas semirretas sob $w=z^2$ na origem:
1. Tome semirretas com ângulos $\theta$ e $\theta+\phi$ partindo de 0.
2. Eleve ao quadrado: suas imagens partem de 0 com ângulos $2\theta$ e $2\theta+2\phi$.
3. Compare: o ângulo de abertura $\phi$ torna-se $2\phi$.

Assim, $w=z^2$ não é conforme em 0, onde $w'=0$: os pontos críticos multiplicam os ângulos pela ordem de anulamento, e a conformidade vale apenas longe deles.

## Resolvido: transformações de Möbius são conformes na esfera

Verifique $w=(az+b)/(cz+d)$ com $ad-bc \ne 0$:
1. Derive pela regra do quociente: $w'=(ad-bc)/(cz+d)^2$.
2. Teste os zeros: o numerador $ad-bc$ é uma constante não nula, então $w'$ nunca se anula.
3. Conclua a conformidade em todo ponto, incluindo $\infty$ após a mudança de carta.

Portanto, toda transformação de Möbius é um automorfismo conforme da esfera; elas são exatamente as aplicações conformes bijetoras de si mesma.
