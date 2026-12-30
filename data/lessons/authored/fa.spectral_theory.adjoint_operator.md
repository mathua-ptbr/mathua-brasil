# Operadores adjuntos

O adjunto $T^*$ de um operador limitado em um espaço de Hilbert é caracterizado pela identidade de produto interno $\langle Tx,y\rangle=\langle x,T^*y\rangle$. Ele tem a mesma norma que $T$, seu núcleo é o complemento ortogonal da imagem de $T$ e a dupla adjunção retorna $T$.

## Operadores adjuntos e a identidade de produto interno

Sejam $H$ e $K$ espaços de Hilbert complexos e seja $T:H\to K$ limitado.

## Teorema

Para todo $y\in K$ a aplicação $x\mapsto\langle Tx,y\rangle$ é um funcional linear limitado em $H$, então pelo teorema da representação de Riesz existe um único $T^*y\in H$ com $\langle Tx,y\rangle=\langle x,T^*y\rangle$ para todo $x\in H$. A aplicação $T^*:K\to H$ é linear e limitada.

### Esboço da demonstração

**Demonstração da limitação:** tomando $x=T^*y/\|T^*y\|$ obtém-se $\|T^*y\|^2=\langle T(T^*y),y\rangle\le\|T\|\|T^*y\|\|y\|$, logo $\|T^*y\|\le\|T\|\|y\|$. A identidade que define o adjunto quantifica sobre todos os $x\in H$ e $y\in K$.

## Exemplo resolvido

Para a matriz $2\times2$ $A$ com entradas $a,b,c,d$ e vetores $x=(u,v)$, $y=(r,s)$, o lado esquerdo é $(au+bv)r+(cu+dv)s$. Com $a=1$, $b=2$, $c=3$, $d=4$, $u=5$, $v=-1$, $r=2$, $s=6$ obtemos $Ax=(3,11)$ e $\langle Ax,y\rangle=3\cdot2+11\cdot6=72$, que é igual a $\langle x,A^*y\rangle$.

## Núcleos, imagens e anuladores

Para um operador limitado $T:H\to K$ o adjunto satisfaz $\ker T^*=(\operatorname{ran}T)^\perp$ e $\overline{\operatorname{ran}T^*}=(\ker T)^\perp$. **Demonstração:** $y\in\ker T^*$ se, e somente se, $T^*y=0$ se, e somente se, $\langle x,T^*y\rangle=0$ para todo $x$ se, e somente se, $\langle Tx,y\rangle=0$ para todo $x$ se, e somente se, $y\perp\operatorname{ran}T$. A segunda identidade segue tomando complementos ortogonais, ou aplicando a primeira a $T^*$. Se $T$ é uma aplicação linear de $\mathbb{C}^n$ em $\mathbb{C}^m$ de posto $r$, então $T^*$ aplica $\mathbb{C}^m$ em $\mathbb{C}^n$ com o mesmo posto $r$, logo $\dim\ker T^*=m-r$. Com $n=10$, $m=8$ e $r=1$ isso dá $\dim\ker A^*=8-1=7$. Observe que a identidade para a imagem usa o fecho: sem imagem fechada, $\operatorname{ran}T$ não precisa ser igual a $(\ker T^*)^\perp$.

## Norma, duplo adjunto e positividade

O adjunto satisfaz $(T^*)^*=T$, $(S+T)^*=S^*+T^*$, $(\lambda T)^*=\overline{\lambda}T^*$ e $(TS)^*=S^*T^*$ sempre que as composições estão definidas. A norma de operador satisfaz $\|T^*\|=\|T\|$ e $\|T^*T\|=\|T\|^2$. **Esboço da demonstração:** $\|T^*\|\le\|T\|$ foi mostrado acima; aplicando-o a $T^*$ e usando $T^{**}=T$ obtém-se a igualdade. Para o produto, $\|T^*T\|\le\|T^*\|\|T\|=\|T\|^2$, enquanto $\|Tx\|^2=\langle Tx,Tx\rangle=\langle x,T^*Tx\rangle\le\|x\|\|T^*T\|\|x\|$ fornece a desigualdade inversa após tomar supremos sobre vetores unitários. Com $\|A\|=r=11$ o valor de $\|A^*A\|$ é $11^2=121$. Essas identidades exigem o produto interno do espaço de Hilbert; em um espaço de Banach o operador dual vive em $X^*$ e tem uma estrutura algébrica diferente.

## Contraexemplo

Seja $D=\operatorname{diag}(1/n)$ em $\ell^2$. Sua imagem é densa mas não fechada, e seu adjunto é $D^*=D$ com $\ker D^*=\{0\}$. O complemento ortogonal de $\ker D^*$ é todo o $\ell^2$, enquanto $\operatorname{ran}D$ é um subespaço próprio denso. Isso refuta a afirmação $\operatorname{ran}T=(\ker T^*)^\perp$; a identidade correta tem o fecho no lado esquerdo, $\overline{\operatorname{ran}T^*}=(\ker T)^\perp$.

### Erro comum

Supor que a igualdade das imagens vale sem tomar fechos, ou usar a transposta sem conjugação complexa em um espaço de Hilbert complexo. Também esquecer que a limitação de $T$ é necessária para que $T^*$ esteja definido em todo o $K$; um operador ilimitado tem adjunto apenas em um domínio possivelmente menor.

## Conceitos relacionados

Esta aula se apoia em operadores limitados e no teorema da representação de Riesz. Ela prepara Operadores autoadjuntos, Operadores normais, Operadores simétricos e condições de domínio e o teorema espectral.
