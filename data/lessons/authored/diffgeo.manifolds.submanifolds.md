# Subvariedades mergulhadas e conjuntos de nível

Subvariedades mergulhadas são subconjuntos que localmente são fatias de coordenadas. O teorema do valor regular fornece o suprimento padrão de exemplos a partir de conjuntos de nível.

## Definição

Um subconjunto $S\subseteq M$ é uma subvariedade mergulhada de dimensão $k$ de uma variedade suave $M$ de dimensão $m$ se, em torno de cada $p\in S$, existe uma carta $(U,\varphi)$ de $M$ tal que
$$\varphi(U\cap S)=\{x\in\varphi(U):x^{k+1}=\cdots=x^m=0\}.$$
Equivalentemente, $S$ é localmente o conjunto de zeros de $m-k$ funções suaves com diferenciais independentes. Se $F:M^m\to N^n$ é suave e $c\in N$ é um valor regular, ou seja, $dF_p$ é sobrejetora para todo $p\in F^{-1}(c)$, então $F^{-1}(c)$ é uma subvariedade mergulhada de dimensão $m-n$.

## Teorema e demonstração

**Teorema.** Sob a hipótese de regularidade acima, todo conjunto de nível regular não vazio $F^{-1}(c)$ tem dimensão $m-n$ e satisfaz
$$T_pF^{-1}(c)=\ker dF_p$$
em cada um de seus pontos. Se $m<n$, um valor regular não pode estar na imagem quando $m-n<0$; se $m=n$, o conjunto de nível é discreto.

**Esboço da demonstração.** Translade $c$ para 0 e escolha coordenadas em torno de $p$ e de $c$. Como $dF_p$ tem posto $n$, um menor $n\times n$ do jacobiano é invertível. Pelo teorema da função implícita, as $n$ coordenadas correspondentes se escrevem como funções suaves das $m-n$ variáveis restantes, o que fornece um gráfico sobre um aberto de $\mathbb R^{m-n}$. Derivando $F(x)=c$, mostra-se que os vetores tangentes estão em $\ker dF_p$, e ambos os espaços têm dimensão $m-n$.

## Exemplo resolvido

Seja $F:\mathbb R^4\to\mathbb R^2$ dada por $F(x_1,x_2,x_3,x_4)=(x_1,x_2)$. A diferencial é a matriz constante $2\times4$ com linhas $(1,0,0,0)$ e $(0,1,0,0)$, que tem posto 2 em todos os pontos. Todo valor é regular e $F^{-1}(c)$ é uma subvariedade mergulhada de dimensão 2, o plano afim $x_1=c_1$ e $x_2=c_2$. Para um exemplo curvo, $S^2$ em $\mathbb R^3$ tem dimensão 2 e espaço tangente em $p$ ortogonal a $p$.

## Contraexemplo

Para $F(x,y)=x^2-y^2$, a diferencial se anula em $(0,0)$, logo 0 não é um valor regular. O conjunto de nível $F^{-1}(0)$ é a união das retas $y=x$ e $y=-x$, que não é uma subvariedade de dimensão 1 nas proximidades da origem.

## Erros comuns

Não se deve enunciar o teorema do valor regular para um conjunto de nível sem verificar todos os pontos da fibra. Além disso, uma imersão injetora não é automaticamente uma subvariedade mergulhada, a menos que seja um homeomorfismo sobre sua imagem com a topologia induzida.

## Conceitos relacionados

Baseia-se em imersões e submersões, além do teorema da função implícita. Prepara a segunda forma fundamental e a teoria de curvatura de superfícies.
