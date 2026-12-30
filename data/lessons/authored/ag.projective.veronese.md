# Mergulhos de Veronese

O mergulho de Veronese envia o espaço projetivo para um espaço projetivo maior usando todos os monômios de um grau fixado. É um mergulho fechado que faz toda seção por hiperplano corresponder a uma hipersuperfície de grau d no espaço original. A construção transforma equações arbitrárias de grau d em equações lineares nas novas coordenadas e, portanto, é uma ferramenta padrão para reduzir problemas projetivos não lineares à álgebra linear sobre potências simétricas.

## Definições e hipóteses

Seja $k$ um corpo e fixe um inteiro $d\ge1$. Seja $M_d$ o conjunto dos monômios de grau $d$ nas variáveis $x_0,\dots,x_n$; sua cardinalidade é
$$N_d=\binom{n+d}{d}.$$
A aplicação de Veronese de grau $d$ é
$$\nu_d:\mathbb{P}^n_k\longrightarrow\mathbb{P}^{N_d-1}_k,\qquad [x_0:\dots:x_n]\longmapsto [m(x) : m\in M_d],$$
em que cada monômio de grau $d$ é calculado em $x$ e a lista resultante é tomada em uma ordem fixada.

**Definição.** Todos os monômios de grau $d$ escalam por $\lambda^d$ sob $x\mapsto\lambda x$, logo $\nu_d$ está bem definida. A imagem é a variedade de Veronese de grau $d$. Para $n=1$ a imagem é a curva normal racional de grau $d$ em $\mathbb{P}^d_k$.

## Teorema e demonstração

**Teorema.** A aplicação de Veronese $\nu_d:\mathbb{P}^n_k\to\mathbb{P}^{N_d-1}_k$ é um mergulho fechado. Sua imagem tem dimensão $n$ e grau $d^n$. Toda subvariedade fechada de $\mathbb{P}^n_k$ definida por equações de grau $d$ torna-se uma seção linear da variedade de Veronese, de modo que $\nu_d$ identifica hipersuperfícies de grau $d$ em $\mathbb{P}^n_k$ com seções por hiperplano de $\nu_d(\mathbb{P}^n_k)$.

**Esboço da demonstração.** Escolha o monômio $x_i^d$ para exibir a inversa na carta em que $x_i\neq0$. Se $x_i=1$, a coordenada $x_i^{d-1}x_j$ é igual a $x_j$, de modo que as coordenadas projetivas originais são recuperadas racionalmente como razões de coordenadas de Veronese. Assim, $\nu_d$ é injetora e sua inversa é regular em cada carta, o que prova que é um mergulho fechado. Um polinômio homogêneo de grau $d$ é uma combinação linear de monômios de grau $d$, logo torna-se uma forma linear nas coordenadas do contradomínio, o que prova a afirmação sobre seções lineares. O cálculo do grau usa o coeficiente líder do polinômio de Hilbert da imagem ou o número de interseção de $n$ hiperplanos gerais, cada um puxando de volta para um divisor de grau $d$; o produto é $d^n$. Essa derivação mostra como a aplicação de Veronese lineariza equações homogêneas de grau $d$.

## Exemplo resolvido e modos de falha

**Exemplo resolvido.** Para $n=1$ e $d=2$ a aplicação é
$$\nu_2:\mathbb{P}^1_k\to\mathbb{P}^2_k,\qquad [s:t]\longmapsto [s^2:st:t^2].$$
Escrevendo as coordenadas do contradomínio como $[x:y:z]$, a imagem satisfaz $xz-y^2=0$, pois $s^2t^2-(st)^2=0$. A cônica é lisa e a aplicação é um isomorfismo de $\mathbb{P}^1$ sobre ela. Sobre $\mathbb{F}_2$ o domínio tem três pontos $[1:0],[0:1],[1:1]$, que se aplicam em $[1:0:0]$, $[0:0:1]$ e $[1:1:1]$, que são três pontos sobre a cônica $xz=y^2$.

**Contraexemplo.** Uma aplicação que usa apenas um subconjunto próprio dos monômios de grau $d$ pode não ser um mergulho. Por exemplo, sobre um corpo de característica diferente de dois, a aplicação $\mathbb{P}^1\to\mathbb{P}^1$ dada por $[s:t]\mapsto[s^2:t^2]$ está bem definida, tem grau 2 e não é injetora: $[1:1]$ e $[1:-1]$ se aplicam no mesmo ponto $[1:1]$. A aplicação de Veronese completa de grau 2 inclui o monômio $st$, que separa esses pontos. Assim, tomar todos os monômios de grau $d$ é essencial para a propriedade de mergulho.

**Erro comum.** Os estudantes frequentemente enunciam incorretamente a dimensão do contradomínio como o número de monômios de grau $d$, em vez de uma unidade a menos. O contradomínio projetivo tem $\binom{n+d}{d}-1$ dimensões porque a lista de monômios é um sistema de coordenadas homogêneas em um espaço projetivo. Para $n=1$ e $d=2$ há três monômios, logo o contradomínio é $\mathbb{P}^2$, de dimensão dois, e não dimensão três.

## Conceitos relacionados

Esta aula se apoia em espaço projetivo, anéis de coordenadas homogêneas e geometria de quádricas. Ela alimenta potências simétricas, curvas normais racionais e sistemas lineares no espaço projetivo.
