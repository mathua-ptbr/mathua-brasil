# Variedades lineares e subespaços afins

As variedades lineares são os conjuntos algébricos afins definidos por polinômios lineares. São as variedades mais simples e aquelas cujas soluções são governadas inteiramente pela álgebra linear: o conjunto solução de um sistema linear é vazio ou um subespaço afim cuja dimensão é o número de variáveis menos o posto da matriz de coeficientes. Sobre corpos finitos, essa descrição transforma a dimensão em uma contagem exata de pontos.

## Definições e hipóteses

Seja $k$ um corpo e sejam $A\in M_{m\times n}(k)$ e $b\in k^m$. O conjunto solução do sistema linear $Ax=b$ é
$$X=\{x\in k^n:Ax=b\}.$$
Cada linha de $A$ é um polinômio linear $\sum_{j=1}^n a_{ij}x_j-b_i=0$, logo $X$ é um conjunto algébrico afim. Um conjunto não vazio dessa forma é um subespaço afim de $\mathbb{A}^n_k$ de dimensão $n-\operatorname{rank}(A)$.

**Definição.** Uma variedade linear afim em $\mathbb{A}^n_k$ é um conjunto da forma $V(L)$, em que $L$ é uma coleção de polinômios lineares afins. Seu espaço de direção é o núcleo $\ker(A)$ da parte linear homogênea. A codimensão é a dimensão do espaço das linhas de $A$, que é igual a $\operatorname{rank}(A)$ quando o sistema é compatível.

## Teorema e demonstração

**Teorema.** Seja $A\in M_{m\times n}(k)$ com $r=\operatorname{rank}(A)$. Se $b\notin\operatorname{im}(A)$, então o sistema $Ax=b$ não tem soluções e $X=\emptyset$. Se $b\in\operatorname{im}(A)$, então $X=x_0+\ker(A)$ para qualquer solução particular $x_0$, de modo que $X$ é um subespaço afim de dimensão $n-r$. Sobre o corpo finito $\mathbb{F}_q$, um tal subespaço não vazio tem exatamente $q^{n-r}$ pontos.

**Esboço da demonstração.** O escalonamento da matriz aumentada $[A\mid b]$ produz $r$ linhas de pivô e $m-r$ linhas nulas; uma linha nula com lado direito não nulo é incompatível, enquanto, caso contrário, existe uma solução particular por substituição regressiva. O sistema homogêneo $Ay=0$ tem $n-r$ variáveis livres, logo $\ker(A)$ tem dimensão $n-r$ pelo teorema do posto e da nulidade. Toda solução de $Ax=b$ difere de $x_0$ por um elemento de $\ker(A)$, o que fornece $X=x_0+\ker(A)$. Sobre $\mathbb{F}_q$, um espaço vetorial de dimensão $(n-r)$ tem $q^{n-r}$ elementos. Essa dedução mostra que a dimensão geométrica é exatamente a nulidade da álgebra linear.

Consequentemente, dois subespaços afins obtidos por listas diferentes de equações coincidem precisamente quando seus conjuntos solução e seus ideais coincidem, de modo que equações redundantes não alteram a variedade, mas alteram a apresentação.

## Exemplo resolvido e modos de falha

**Exemplo resolvido.** Em $\mathbb{A}^3_{\mathbb{F}_3}$, imponha as equações $x+y+z=1$ e $x-y=0$. A matriz de coeficientes tem linhas $(1,1,1)$ e $(1,-1,0)$ sobre $\mathbb{F}_3$. O determinante das duas primeiras colunas é $-1-1=-2\equiv1\not\equiv0$, logo o posto é 2. O conjunto solução tem, portanto, dimensão $3-2=1$ e contém $3^1=3$ pontos. Resolvendo, obtém-se $y=x$ e $z=1-2x=1+x$ em $\mathbb{F}_3$, de modo que os pontos são $(0,0,1),(1,1,2),(2,2,0)$.

**Contraexemplo.** As equações $x=0$ e $x=1$ em $\mathbb{A}^1_k$ são incompatíveis, logo seu conjunto de zeros comum é vazio. O conjunto vazio é um conjunto algébrico afim, mas não é um subespaço afim, e sua dimensão é convencionalmente menos infinito. Deve-se verificar a compatibilidade antes de aplicar a fórmula $n-\operatorname{rank}(A)$.

**Erro comum.** Um erro frequente é subtrair o número de equações da dimensão do espaço ambiente mesmo quando as equações são dependentes. Por exemplo, o sistema $x=0$ e $2x=0$ em $\mathbb{A}^2$ tem duas equações, mas posto um, logo sua dimensão de solução é $2-1=1$ (o eixo $y$) e não $2-2=0$. Calcule sempre o posto da matriz de coeficientes em vez de contar linhas.

## Conceitos relacionados

Esta aula se apoia em conjuntos algébricos afins e sistemas lineares. Ela fundamenta subespaços projetivos, espaços tangentes como variedades lineares e aproximações tangentes a pontos lisos.
