# Homeomorfismos

**Homeomorfismo:** Um homeomorfismo é uma bijeção $f: X \to Y$ que é contínua e cuja inversa é contínua. Quando existe um, $X$ e $Y$ são topologicamente iguais: eles têm os mesmos conjuntos abertos a menos da renomeação dos pontos.

## Mesma forma, métrica diferente

A distância não faz parte da topologia. Esticar ou dobrar um espaço sem rasgar ou colar dá um homeomorfismo, ainda que as distâncias mudem. Um quadrado e um círculo são homeomorfos, e o mesmo vale para o intervalo aberto $(0,1)$ e toda a reta real.

## Resolvido: o intervalo aberto é a reta

1. Defina $f(x) = \tan(\pi(x - 1/2))$ em $(0, 1)$.
2. Quando $x$ percorre de 0 a 1, o ângulo percorre de $-\pi/2$ a $\pi/2$, e a tangente percorre todo o $\mathbb{R}$.
3. A inversa é $\arctan$, que é contínua, logo $f$ é um homeomorfismo.

## Invariantes topológicos

Uma propriedade preservada por todo homeomorfismo é um invariante topológico. Conexidade, compacidade, a propriedade de Hausdorff e o número de componentes conexas são invariantes; limitação, diâmetro e a métrica particular não são. Os invariantes são como se prova que dois espaços não são homeomorfos: encontre uma propriedade que um tem e o outro não tem.
