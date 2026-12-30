# Teorema de Frobenius e distribuições

O teorema de Frobenius caracteriza quando um subfibrado suave do fibrado tangente se integra a uma folheação. O teste é o fechamento dos colchetes, ou, equivalentemente, uma condição de Pfaff envolvendo a derivada exterior.

## Definição

Uma distribuição $D$ de posto $k$ em uma variedade suave $M$ de dimensão $n$ é um subfibrado suave de posto $k$ de $TM$. Um referencial local $X_1,\dots,X_k$ gera $D$. A distribuição é involutiva se $[X_i,X_j]\in\Gamma(D)$ para todos $i,j$ e para todo referencial local. Uma variedade integral $L$ satisfaz $T_pL=D_p$ para todo $p\in L$. Se $D$ é o núcleo comum de 1-formas independentes $\omega^1,\dots,\omega^{n-k}$, a condição de Pfaff é
$$d\omega^a\wedge\omega^1\wedge\cdots\wedge\omega^{n-k}=0.$$

## Teorema e demonstração

**Teorema.** Teorema de Frobenius: uma distribuição suave $D$ de posto constante é integrável se e somente se é involutiva. Em coordenadas locais adaptadas a $D$,
$$D=\operatorname{span}\{\partial_{x^1},\dots,\partial_{x^k}\},$$
e as variedades integrais são as fatias $x^{k+1}=\text{const},\dots,x^n=\text{const}$. A condição de Pfaff é equivalente à involutividade.

**Esboço da demonstração.** Se $X,Y$ são tangentes a uma variedade integral $L$, seu comutador é tangente a $L$ em coordenadas locais sobre $L$, logo a integrabilidade implica a involutividade. Reciprocamente, escolha um referencial local $X_1,\dots,X_k$ de um $D$ involutivo. Use os fluxos dos campos do referencial para construir coordenadas adaptadas: faça $x^1=t$ ao longo do fluxo de $X_1$ e complete com coordenadas $x^2,\dots,x^n$. A involutividade garante que os campos vetoriais coordenados comutam sobre $D$ e geram as fatias $x^{k+1},\dots,x^n$ constantes. Na formulação de Pfaff, aplique o lema de Cartan a $d\omega^a\wedge\omega^1\wedge\cdots\wedge\omega^{n-k}=0$ para encontrar funções locais $y^a$ com $\omega^a=\sum_b A^a_b\,dy^b$; seus conjuntos de nível são as folhas integrais.

## Exemplo resolvido

Em $\mathbb R^3$, os planos horizontais $D=\operatorname{span}\{\partial_x,\partial_y\}$ são involutivos porque $[\partial_x,\partial_y]=0$, e se integram às fatias $z=\text{const}$. Em contrapartida, tome $X=\partial_x$ e $Y=\partial_y+x\partial_z$. Então
$$[X,Y]f=\partial_x(f_y+xf_z)-\partial_y f_x-x\partial_zf_x=f_z,$$
logo $[X,Y]=\partial_z\notin D$. Se um campo vetorial $aX+bY$ fosse igual a $\partial_z$, a componente em $\partial_y$ forçaria $b=0$ e, em seguida, a componente em $\partial_x$ forçaria $a=0$, o que é impossível. Assim, $D$ não é involutiva e não possui superfícies integrais.

## Contraexemplo

Tome $D=\ker(dz-y\,dx)$ em $\mathbb R^3$. Aqui $\omega=dz-y\,dx$ e $d\omega=dx\wedge dy$, logo
$$d\omega\wedge\omega=dx\wedge dy\wedge dz\ne0.$$
Um referencial local é $\partial_y$ e $\partial_x+y\partial_z$; seu colchete é $\partial_z$, e $\omega(\partial_z)=1$, de modo que o colchete sai de $D$. Essa distribuição de contato não é integrável.

## Erros comuns

Uma 1-forma suave não nula nem sempre define superfícies; a condição de Pfaff envolve $d\omega$. Além disso, verificar os colchetes para um único par do referencial é insuficiente: todo par de seções de $D$ deve fechar em $D$.

## Conceitos relacionados

Baseia-se na derivada de Lie e nas formas fechadas e exatas, tendo a transversalidade como pré-requisito relacionado. É a base geométrica da involutividade na teoria de Lie.
