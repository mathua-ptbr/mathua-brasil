# Funtores contravariantes

Um funtor contravariante inverte a direção das flechas e troca a ordem da composição. Ele é o mesmo que um funtor covariante a partir da categoria oposta, de modo que todos os enunciados covariantes têm duais contravariantes. Esta aula apresenta a definição, calcula funtores contravariantes entre categorias finas e categorias discretas e os relaciona a pré-feixes e grupos opostos.

## Definição e notação

Um **funtor contravariante** $F:\mathcal{C}\to\mathcal{D}$ associa um objeto $F(x)$ a cada objeto e um morfismo $F(f):F(y)\to F(x)$ a cada morfismo $f:x\to y$. Ele satisfaz $F(1_x)=1_{F(x)}$ e $F(g\circ f)=F(f)\circ F(g)$ sempre que $g\circ f$ está definida. Equivalentemente, $F$ é um funtor covariante $\mathcal{C}^{\mathrm{op}}\to\mathcal{D}$.

## Funtores contravariantes invertem a composição

Como $F$ inverte as flechas, o composto $g\circ f$ em $\mathcal{C}$ é levado em $F(f)\circ F(g)$ em $\mathcal{D}$. Um funtor contravariante entre categorias finas é uma aplicação que inverte a ordem: se $x\le y$, então existe um morfismo $x\to y$, logo deve existir um morfismo $F(y)\to F(x)$, ou seja, $F(y)\le F(x)$. Inverter a cadeia de chegada transforma aplicações que invertem a ordem em aplicações que preservam a ordem, de modo que o número de uma cadeia de $m$ elementos para uma cadeia de $n$ elementos é $\binom{m+n-1}{m}$.

## Funtores contravariantes em categorias discretas

A oposta de uma categoria discreta é a mesma categoria discreta, então um funtor contravariante da categoria discreta sobre $n$ objetos para a categoria discreta sobre $m$ objetos é simplesmente uma atribuição de um objeto de chegada a cada objeto de partida. Há $m^n$ tais funtores contravariantes. Isso é uma verificação útil de que a contravariância afeta apenas as direções das flechas, não a liberdade das atribuições de objetos.

## Funtores contravariantes entre monoides cíclicos

Vendo os grupos cíclicos $C_m$ e $C_n$ como categorias com um único objeto, um funtor contravariante $C_m\to C_n$ é um homomorfismo de monoides de $C_m^{\mathrm{op}}$ para $C_n$. Para um grupo cíclico, a oposta é isomorfa ao próprio grupo por meio da inversão, que é um isomorfismo porque grupos cíclicos são abelianos. O número de funtores é, portanto, ainda $\gcd(m,n)$, coincidindo com a contagem covariante nesse contexto comutativo.

## Teorema e esboço de prova

**Proposição.** Um funtor contravariante $F:\mathcal{C}\to\mathcal{D}$ é o mesmo dado que um funtor covariante $\mathcal{C}^{\mathrm{op}}\to\mathcal{D}$ e preserva isomorfismos, levando-os em isomorfismos na direção inversa.

- Prova. Defina $\widetilde{F}:\mathcal{C}^{\mathrm{op}}\to\mathcal{D}$ coincidindo com $F$ nos objetos. Um morfismo $f:x\to y$ em $\mathcal{C}^{\mathrm{op}}$ é um morfismo $f:y\to x$ em $\mathcal{C}$ e $F$ fornece um morfismo $F(f):F(x)\to F(y)$ em $\mathcal{D}$, que tem a direção correta para $\widetilde{F}$, já que $\widetilde{F}(x)=F(x)$ e $\widetilde{F}(y)=F(y)$. Para flechas composáveis em $\mathcal{C}^{\mathrm{op}}$, a ordem da composição é invertida em $\mathcal{C}$, então a lei de composição contravariante $F(g\circ f)=F(f)\circ F(g)$ torna-se a lei de composição covariante para $\widetilde{F}$ e $F(1_x)=1_{F(x)}$ dá a preservação das identidades. Se $f$ tem inverso $g$, as equações $F(g)\circ F(f)=F(f\circ g)=1_{F(x)}$ e $F(f)\circ F(g)=F(g\circ f)=1_{F(y)}$ mostram que $F$ leva isomorfismos em isomorfismos com direção invertida.

## Exemplo resolvido

Um funtor contravariante de uma cadeia de 3 elementos para uma cadeia de 4 elementos é uma aplicação que inverte a ordem. Seu número é $\binom{3+4-1}{3}=\binom{6}{3}=20$. Um funtor contravariante da categoria discreta sobre 4 objetos para a categoria discreta sobre 3 objetos tem $3^4=81$ escolhas. Um funtor contravariante entre os grupos cíclicos $C_6$ e $C_9$ como categorias com um único objeto tem $\gcd(6,9)=3$ escolhas.

## Contraexemplo e erro comum

Na categoria dos conjuntos, a construção da imagem inversa $X\mapsto\mathcal{P}(X)$, que leva uma função $f:X\to Y$ na aplicação de pré-imagem $f^{-1}:\mathcal{P}(Y)\to\mathcal{P}(X)$, é um funtor contravariante genuíno. A construção da imagem direta leva $f:X\to Y$ em $f[\cdot]:\mathcal{P}(X)\to\mathcal{P}(Y)$ e é covariante. Tentar fazer um único funtor levar $f$ às vezes na imagem direta e às vezes na imagem inversa destrói a composição, a menos que se restrinja a bijeções.

### Erro comum

Um erro frequente é escrever $F(g\circ f)=F(g)\circ F(f)$ para um funtor contravariante. Inverter as flechas inverte a composição, então a lei correta é $F(g\circ f)=F(f)\circ F(g)$. Escrever a composição na ordem errada causa erros ao calcular compostos em pré-feixes e categorias opostas.

## Conceitos relacionados

Esta aula se apoia em funtores covariantes e categorias opostas. Ela conduz a pré-feixes, funtores hom contravariantes, o lema de Yoneda e a categoria dos elementos.
