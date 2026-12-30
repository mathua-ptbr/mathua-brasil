# Teorema de Hopf-Rinow

O teorema de Hopf-Rinow reúne várias consequências globais da completude em uma variedade riemanniana conexa. Em particular, todo par de pontos é unido por uma geodésica minimizante.

## Definição

Uma variedade riemanniana conexa $(M,g)$ satisfaz as hipóteses de Hopf-Rinow quando é completa como espaço métrico ou geodesicamente completa. Para um ponto $p\in M$, o raio de injetividade é o maior raio no qual $\exp_p$ é um difeomorfismo sobre sua imagem, e o diâmetro é $\sup_{p,q}d_g(p,q)$ quando finito. Um ponto de corte ao longo de uma geodésica é o primeiro ponto em que a geodésica deixa de minimizar globalmente.

## Teorema e demonstração

**Teorema.** Teorema de Hopf-Rinow: para uma variedade riemanniana conexa, as afirmações a seguir são equivalentes:
(1) $(M,d_g)$ é completa;
(2) toda geodésica se estende para todo tempo real;
(3) todo subconjunto fechado e limitado de $M$ é compacto;
(4) para todo par $p,q\in M$ existe uma geodésica minimizante unindo $p$ a $q$.
Consequentemente, uma variedade riemanniana conexa compacta é completa, e uma variedade completa tem diâmetro finito somente se for limitada.

**Esboço da demonstração.** A implicação da completude métrica para a extensão geodésica usa a existência local de geodésicas e o fato de que uma geodésica maximal de tempo de vida finito teria, caso contrário, valores de parâmetro formando uma sequência de Cauchy com limite interior. Reciprocamente, a completude geodésica faz com que $\exp_p$ esteja definida em todo o $T_pM$. Para qualquer $q$, escolha uma sequência minimizante de curvas de $p$ a $q$ e use o teorema de Arzelà-Ascoli em um intervalo compacto de parâmetros após reparametrizar pelo comprimento de arco; uma curva limite é uma geodésica minimizante de $p$ a $q$. Para provar que as bolas fechadas são compactas, mostre que toda sequência em uma bola fechada pode ser estendida a uma semirreta geodésica e use a compacidade local da esfera unitária tangente. Por fim, a compacidade das bolas fechadas fornece a limitação e a completude das sequências de Cauchy por compacidade.

## Exemplo resolvido

A esfera redonda $S^n$ de raio $R$ é compacta, logo completa. Seu diâmetro é $\pi R$, e todo par de pontos é unido por um arco de círculo máximo minimizante de comprimento no máximo $\pi R$. Para $R=2$ o diâmetro é $2\pi$ e o raio de injetividade em todo ponto é $\pi$. O toro quadrado plano de lado 6 é completo com raio de injetividade 3, pois o vetor não nulo mais curto da rede tem comprimento 6 e a metade dele é o raio de corte.

## Contraexemplo

O disco aberto de raio 1 com a métrica euclidiana é incompleto: uma geodésica radial atinge a fronteira em tempo finito e para, e uma bola fechada e limitada de raio $1/2$ dentro do disco é compacta, mas há subconjuntos fechados e limitados próximos à fronteira que não são compactos no disco. Além disso, um plano perfurado incompleto tem bolas fechadas limitadas que não são compactas porque contêm sequências convergindo para a origem removida. Assim, a completude não pode ser dispensada da equivalência.

## Erros comuns

Completude não significa compacidade: $\mathbb R^n$ é completo e não compacto. A compacidade implica completude, mas a recíproca é falsa. Além disso, uma geodésica que é minimizante até o ponto de corte pode deixar de minimizar além dele, por exemplo um arco de círculo máximo maior que meio círculo máximo em uma esfera.

## Conceitos relacionados

Baseia-se em completude, coordenadas normais e compacidade. É usado em geometria de comparação, convexidade geodésica e geometria riemanniana global.
