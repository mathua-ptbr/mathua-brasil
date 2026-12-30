# Cartas afins do espaço projetivo

As cartas afins decompõem o espaço projetivo em pedaços que se parecem com o espaço afim comum. Nas sobreposições, os pedaços são colados por funções de transição racionais, e essas funções de transição codificam toda a informação global sobre o espaço projetivo. A decomposição em cartas é a ferramenta básica para transformar um problema homogêneo em equações afins que podem ser analisadas uma coordenada de cada vez.

## Definições e hipóteses

Em $\mathbb{P}^n_k$, a carta padrão $U_i=\{ [x_0:\dots:x_n] : x_i\neq 0\}$ é identificada com $\mathbb{A}^n_k$ pelas coordenadas
$$t_j^{(i)}=\frac{x_j}{x_i}\quad(j\neq i).$$
**Definição.** Na sobreposição $U_i\cap U_j$ tem-se $t_j^{(i)}=x_j/x_i\neq0$ e a transição da carta $i$ para a carta $j$ é
$$t_k^{(j)}=\frac{x_k}{x_j}=\frac{x_k/x_i}{x_j/x_i}=\frac{t_k^{(i)}}{t_j^{(i)}},\qquad t_i^{(j)}=\frac{1}{t_j^{(i)}}.$$
Esta é uma aplicação racional regular no aberto principal $t_j^{(i)}\neq0$, e as funções de transição satisfazem a identidade de cociclo nas sobreposições triplas. Geometricamente, cada variedade projetiva é analisada intersectando-a com essas cartas e passando às equações afins definidoras obtidas ao fazer $x_i=1$.

## Teorema e demonstração

**Teorema.** As cartas padrão $U_0,\dots,U_n$ formam uma cobertura aberta afim de $\mathbb{P}^n_k$, e para cada $i$ a aplicação $\varphi_i:U_i\to\mathbb{A}^n_k$ acima é um isomorfismo de variedades algébricas. Na sobreposição $U_i\cap U_j$, a aplicação de transição é um isomorfismo entre subconjuntos abertos principais de $\mathbb{A}^n_k$.

**Esboço da demonstração.** Um ponto $[x]$ tem ao menos uma coordenada não nula, logo pertence a pelo menos um $U_i$, o que fornece a cobertura. A inversa de $\varphi_i$ envia $(t_j)_{j\neq i}$ para $[t_0:\dots:1:\dots:t_n]$ com 1 inserido na posição $i$; compondo em qualquer ordem retornam-se as coordenadas originais, pois a reescalagem por $x_i$ normaliza essa posição para 1. Para a sobreposição, fixar $x_i\neq0$ e $x_j\neq0$ corresponde, sob $\varphi_i$, a $t_j^{(i)}\neq0$, de modo que a fórmula de transição é um quociente de funções regulares com denominador não nulo nesse aberto principal. Essa dedução mostra que o espaço projetivo é localmente afim e que os denominadores registram os pontos no infinito.

## Exemplo resolvido e modos de falha

**Exemplo resolvido.** Tome $\mathbb{P}^1_{\mathbb{F}_5}$ com coordenadas homogêneas $[x_0:x_1]$. A carta $U_0$ tem coordenada $t=x_1/x_0$ e cinco pontos $t\in\mathbb{F}_5$. A carta $U_1$ tem coordenada $s=x_0/x_1$ e cinco pontos $s\in\mathbb{F}_5$. A sobreposição é $U_0\cap U_1$, onde $t\neq0$ e $s=1/t$, que tem os quatro pontos $t\in\mathbb{F}_5^\times$. A união tem $5+5-4=6$ pontos, coincidindo com $|\mathbb{P}^1(\mathbb{F}_5)|=5+1=6$. O ponto que falta em $U_0$ é o ponto no infinito $[0:1]$, onde $t$ tem um polo na transição para $s$.

**Contraexemplo.** Uma única carta afim nunca cobre todo o espaço projetivo. Em $\mathbb{P}^1$, o ponto $[0:1]$ está em $U_1$, mas não em $U_0$. Qualquer polinômio na coordenada $t=x_1/x_0$ não é uma função globalmente regular em $\mathbb{P}^1$, a menos que seja constante, pois não pode se estender regularmente através do polo em $[0:1]$. Isso mostra que $\mathbb{P}^1$ não é afim.

**Erro comum.** Os estudantes frequentemente substituem $x_i=1$ em uma equação homogênea e esquecem que os pontos com $x_i=0$ ficam omitidos dessa carta. Por exemplo, a equação $x_0x_1=0$ em $\mathbb{P}^1$ recorta dois pontos $[1:0]$ e $[0:1]$, enquanto fazer $x_0=1$ dá $x_1=0$ e enxerga apenas o primeiro ponto. É preciso examinar todas as cartas para recuperar a interseção projetiva completa.

## Conceitos relacionados

Esta aula se apoia no espaço projetivo. Ela prepara variedades projetivas, homogeneização e contagens de interseção como o teorema de Bézout, que exigem verificar os pontos no infinito.
