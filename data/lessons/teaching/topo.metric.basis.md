# Bases e sub-bases

**Base:** Uma base para uma topologia é uma família de conjuntos abertos tal que todo conjunto aberto é uma união de membros da família, e para qualquer ponto na interseção de dois elementos da base existe um elemento da base que contém o ponto e permanece dentro da interseção.

## Gerando uma topologia a partir de peças menores

Uma base é um conjunto de blocos de construção: a topologia é formada por todas as uniões desses blocos. A segunda condição faz com que as interseções se comportem bem, o que garante que as uniões sejam fechadas sob interseção finita. Em um espaço métrico, as bolas abertas formam uma base, e a topologia que elas geram é a topologia métrica.

## Resolvido: intervalos abertos geram a reta

1. Tome a família de todos os intervalos abertos $(a, b)$ em $\mathbb{R}$.
2. Qualquer conjunto aberto é uma união de intervalos abertos em torno de seus pontos, logo é uma união de elementos da base.
3. Dado um ponto em $(a,b) \cap (c,d)$, a interseção é ela própria um intervalo aberto que contém o ponto, então a condição de base é satisfeita.

Uma sub-base é mais fraca: é qualquer família cujas interseções finitas formam uma base. As semirretas abertas $(-\infty, b)$ e $(a, \infty)$ formam uma sub-base para a topologia usual em $\mathbb{R}$, porque suas interseções são os intervalos abertos.

## Base versus sub-base

Uma base é fechada sob a operação de tomar um elemento da base menor dentro de uma interseção; uma sub-base não precisa ser. Partindo de uma sub-base, tome todas as interseções finitas para obter uma base, depois todas as uniões para obter a topologia. Partindo de uma base, apenas as uniões são necessárias.
