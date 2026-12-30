# Homomorfismos de grupos de Lie e functor de Lie

Um homomorfismo de grupos de Lie diferencia-se na identidade em um homomorfismo de álgebras de Lie. Reciprocamente, o segundo teorema de Lie integra todo homomorfismo de álgebras de Lie quando o grupo de domínio é simplesmente conexo.

## Definição

Seja $F:G\to H$ um homomorfismo de grupos suave entre grupos de Lie com álgebras de Lie $\mathfrak g$ e $\mathfrak h$. Sua diferencial na identidade é a aplicação linear
$$dF_e:\mathfrak g\to\mathfrak h,\qquad X\mapsto\left.\frac d{dt}\right|_{t=0}F(\exp_G(tX)).$$
Ela satisfaz $dF_e([X,Y])=[dF_eX,dF_eY]$, logo é um homomorfismo de álgebras de Lie. A correspondência $G\mapsto\mathfrak g$, $F\mapsto dF_e$ é o functor de Lie dos grupos de Lie para as álgebras de Lie reais de dimensão finita. O núcleo de $F$ é um subgrupo de Lie fechado de $G$ com álgebra de Lie $\ker dF_e$, e a imagem é um subgrupo de Lie imerso de $H$.

## Teorema e demonstração

**Teorema.** O functor de Lie é covariante e preserva composições e identidades. Para um homomorfismo de grupos de Lie $F:G\to H$,
$$F(\exp_G X)=\exp_H(dF_eX)$$
para todo $X\in\mathfrak g$, e $\dim\ker F=\dim\ker dF_e=\dim G-\operatorname{rank}dF_e$. Segundo teorema de Lie: se $G$ é simplesmente conexo, todo homomorfismo de álgebras de Lie $\phi:\mathfrak g\to\mathfrak h$ é a diferencial de um único homomorfismo de grupos de Lie $F:G\to H$. A hipótese de conexidade simples não pode ser dispensada: os homomorfismos contínuos de $S^1$ em si mesmo são classificados por um número inteiro de enrolamento, enquanto o homomorfismo de álgebras de Lie $\mathbb R\to\mathbb R$ dado por qualquer escalar real existe para todo escalar.

**Esboço da demonstração.** Derivando a identidade $F(gh)=F(g)F(h)$ obtém-se a regra da cadeia e mostra-se que $dF_e$ é um homomorfismo de álgebras de Lie após comparar as segundas derivadas mistas ou usar a curva $\exp(tX)\exp(sY)$ e a expansão BCH. A relação com $\exp$ segue porque $t\mapsto F(\exp_G(tX))$ é um subgrupo a um parâmetro de $H$ com velocidade inicial $dF_eX$, logo, por unicidade, é igual a $\exp_H(t\,dF_eX)$; avaliando em $t=1$ obtém-se a identidade exibida. A álgebra de Lie do núcleo é exatamente o núcleo de $dF_e$ porque a aplicação exponencial é um difeomorfismo local na identidade. Para o segundo teorema de Lie, define-se um homomorfismo local próximo da identidade usando coordenadas BCH em $G$ simplesmente conexo; como $G$ é simplesmente conexo, o homomorfismo local estende-se de modo único ao longo de caminhos por continuação analítica e a monodromia é trivial, dando um homomorfismo global cuja diferencial é $\phi$. A unicidade segue porque um grupo de Lie conexo é gerado por qualquer vizinhança da identidade onde a aplicação local está fixada.

## Exemplo resolvido

O homomorfismo determinante $\det:\mathrm{GL}(n,\mathbb R)\to\mathbb R^\times$ tem diferencial na identidade $d(\det)_I(A)=\operatorname{tr}(A)$. Para $n=3$ e $A=\operatorname{diag}(2,-1,4)$ o traço é $2+(-1)+4=5$. O núcleo é $\mathrm{SL}(3,\mathbb R)$ de dimensão $3^2-1=8$, e $d\det$ aplica a álgebra de Lie de dimensão 9 $\mathfrak{gl}(3,\mathbb R)$ sobre a álgebra de Lie de dimensão 1 $\mathbb R$ com dimensão do núcleo $9-1=8$. A aplicação $S^1\to S^1$ dada por $z\mapsto z^k$ é um homomorfismo de Lie com diferencial a multiplicação por $k$ em $\mathbb R$ e núcleo de ordem $k$.

## Contraexemplo

A álgebra de Lie $\mathfrak{so}(2)\cong\mathbb R$ tem o homomorfismo de álgebras de Lie que multiplica por $1/2$, enviando o gerador $J$ em $\frac12 J$. Ele não se integra a um homomorfismo $S^1\to S^1$ porque um homomorfismo de grupos em $S^1$ levanta-se a uma aplicação linear $\theta\mapsto\lambda\theta$ com $\lambda$ inteiro para que esteja bem definida módulo $2\pi$. Para $\lambda=1/2$, $\theta=2\pi$ seria levado à rotação por $\pi$, e não à identidade. Assim, a conexidade simples do domínio é necessária para o segundo teorema de Lie.

## Erros comuns

Nem todo homomorfismo de álgebras de Lie se integra a um homomorfismo global de grupos de Lie em um grupo que não é simplesmente conexo; a condição de integralidade aparece através do grupo fundamental do domínio. Além disso, a dimensão do núcleo da diferencial é igual à dimensão do núcleo do homomorfismo de grupos apenas através da álgebra de Lie da componente identidade do núcleo.

## Conceitos relacionados

Baseia-se em grupos de Lie e álgebras de Lie. Conduz aos três teoremas de Lie, à representação adjunta e à teoria de recobrimento.
