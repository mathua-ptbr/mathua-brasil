# Definição de adjunção por hom-sets

A definição de adjunção por hom-sets empacota uma adjunção como uma bijeção natural entre dois funtores com valores em conjuntos em duas variáveis. É a formulação mais simétrica e computável e torna explícita a naturalidade em ambos os argumentos. Esta aula enuncia a definição por hom-sets, conta hom-sets em conjuntos e categorias finitas e relaciona transformações naturais entre representáveis às bijeções da adjunção.

## Definição e notação

Os funtores $F:\mathcal{C}\to\mathcal{D}$ e $G:\mathcal{D}\to\mathcal{C}$ são adjuntos, escrito $F\dashv G$, se existe uma bijeção $$\varphi_{x,y}:\operatorname{Hom}_{\mathcal{D}}(F(x),y)\xrightarrow{\sim}\operatorname{Hom}_{\mathcal{C}}(x,G(y))$$ para todos os objetos $x\in\mathcal{C}$ e $y\in\mathcal{D}$, natural em $x$ e $y$. A naturalidade em $y$ diz que, para todo $k:y\to y'$ e $f:F(x)\to y$, tem-se $\varphi_{x,y'}(k\circ f)=G(k)\circ\varphi_{x,y}(f)$. A naturalidade em $x$ diz que, para todo $h:x'\to x$ e $f:F(x)\to y$, tem-se $\varphi_{x',y}(f\circ F(h))=\varphi_{x,y}(f)\circ h$.

## Bijeções de hom-sets para adjunções

A bijeção identifica dois hom-sets de mesma cardinalidade. Na categoria dos conjuntos finitos, $\operatorname{Hom}(X,Y)$ tem cardinalidade $|Y|^{|X|}$ porque uma função escolhe uma imagem para cada elemento do domínio. Se $X$ tem $n$ elementos e $Y$ tem $m$ elementos, o hom-set tem $m^n$ morfismos. Uma adjunção impõe que o hom-set correspondente do outro lado tenha a mesma contagem.

## Naturalidade em ambas as variáveis

A naturalidade na segunda variável diz que a pré-composição ou pós-composição com um morfismo $k$ no alvo corresponde, sob $\varphi$, a aplicar $G(k)$. A naturalidade na primeira variável diz que a pré-composição com $F(h)$ corresponde à pré-composição com $h$. Na adjunção produto-exponencial, essa naturalidade é a identidade padrão de currying: o currying comuta com a pré-composição e a pós-composição de funções.

## Hom-sets em categorias finitas

Uma categoria finita com $n$ objetos e exatamente $k$ morfismos em cada hom-set entre objetos distintos tem $n(n-1)$ pares ordenados de objetos distintos. Entre objetos distintos há, portanto, $n(n-1)k$ morfismos no total, e os hom-sets da diagonal contêm os $n$ morfismos identidade. Assim, o número total de morfismos é $n+n(n-1)k$.

## Teorema e esboço de prova

**Teorema.** A definição de adjunção por hom-sets é equivalente à definição por unidade-counidade e à existência de isomorfismos naturais $\operatorname{Hom}_{\mathcal{D}}(F(-),y)\cong\operatorname{Hom}_{\mathcal{C}}(-,G(y))$ para cada $y$.

- Prova. Dada a bijeção natural $\varphi$, defina $\eta_x=\varphi_{x,F(x)}(1_{F(x)})$ e $\varepsilon_y=\varphi_{G(y),y}^{-1}(1_{G(y)})$. A naturalidade em ambas as variáveis mostra que $\eta$ e $\varepsilon$ são transformações naturais, e o mesmo cálculo do teorema da unidade-counidade verifica as identidades triangulares. Reciprocamente, dados $\eta$ e $\varepsilon$ satisfazendo os triângulos, defina $\varphi_{x,y}(f)=G(f)\circ\eta_x$ e sua inversa por $\psi_{x,y}(g)=\varepsilon_y\circ F(g)$; a naturalidade decorre da naturalidade de $\eta$ e $\varepsilon$, e as identidades inversas decorrem das identidades triangulares.

## Exemplo resolvido

Em $\mathbf{Set}$, com $X$ um conjunto de 4 elementos e $Y$ um conjunto de 3 elementos, $\operatorname{Hom}(X,Y)$ tem $3^4=81$ morfismos. Para a adjunção produto-exponencial com $|A|=2$, $|X|=3$ e $|Y|=4$, $\operatorname{Hom}(A\times X,Y)$ tem $4^{2\cdot3}=4^6=4096$ morfismos, coincidindo com $\operatorname{Hom}(X,Y^A)$, que tem $(4^2)^3=16^3=4096$ morfismos. Uma categoria finita com 5 objetos e 2 morfismos em cada hom-set entre objetos distintos tem $5\cdot4\cdot2=40$ morfismos não identidade entre objetos distintos.

## Contraexemplo e erro comum

A bijeção de hom-sets não pode ser uma família arbitrária de bijeções; ela deve ser natural em ambas as variáveis. Por exemplo, para quaisquer dois conjuntos finitos de mesma cardinalidade finita existem bijeções arbitrárias de hom-sets, mas elas podem não se organizar em uma transformação natural. Sem naturalidade não se obtém uma adjunção e não se podem definir unidade e counidade de forma coerente.

### Erro comum

Um erro comum é inverter a ordem da composição na fórmula de naturalidade para a primeira variável. Um morfismo $h:x'\to x$ na fonte dá $F(h):F(x')\to F(x)$, então $\operatorname{Hom}(F(x),y)$ é contravariante em $x$ por pré-composição com $F(h)$. Do mesmo modo, $\operatorname{Hom}(x,G(y))$ é contravariante em $x$ por pré-composição com $h$. Acompanhar ambas as variâncias evita a composição invertida na equação de naturalidade.

## Conceitos relacionados

Esta aula se apoia em funtores adjuntos e funtores hom. Ela conduz à existência de adjuntos via Yoneda, a mônadas, à representabilidade e à preservação de limites por adjuntos à direita.
