# Forma de Killing e álgebras de Lie semissimples

A forma de Killing é o traço do produto de aplicações adjuntas. É uma forma bilinear simétrica invariante cuja não degenerescência detecta a semissimplicidade pelo critério de Cartan.

## Definição

Seja $\mathfrak g$ uma álgebra de Lie de dimensão finita sobre um corpo de característica zero. A forma de Killing é a forma bilinear simétrica
$$B(X,Y)=\operatorname{tr}(\operatorname{ad}_X\circ\operatorname{ad}_Y).$$
Ela é invariante sob a ação adjunta: $B([X,Y],Z)=B(X,[Y,Z])$ para todos $X,Y,Z\in\mathfrak g$. Em uma base $\{e_i\}$ forma-se a matriz de Gram $B_{ij}=B(e_i,e_j)$. Para uma forma real compacta como $\mathfrak{su}(n)$ a forma de Killing é definida negativa; para $\mathfrak{sl}(n,\mathbb R)$ na forma traço padrão ela tem assinatura com direções positivas e negativas. Para $\mathfrak{sl}(2,\mathbb R)$ tem-se
$$B(X,Y)=4\operatorname{tr}(XY),$$
enquanto para $\mathfrak{su}(n)$ a relação fundamental do traço é $B(X,Y)=2n\operatorname{tr}(XY)$ com a convenção anti-hermitiana.

## Teorema e demonstração

**Teorema.** Critério de Cartan para semissimplicidade: uma álgebra de Lie de dimensão finita $\mathfrak g$ sobre um corpo de característica zero é semissimples, ou seja, não possui ideal solúvel não nulo, se e somente se sua forma de Killing $B$ é não degenerada. Para uma álgebra de Lie de dimensão finita de dimensão $n$ com radical de Killing de dimensão $r$, o posto da forma de Killing é $n-r$. Uma álgebra de Lie abeliana tem $B=0$ e não é semissimples quando sua dimensão é positiva. Para $\mathfrak{sl}(2,\mathbb R)$ com base $H=\operatorname{diag}(1,-1)$, $E,F$, a forma de Killing tem entradas matriciais $B(H,H)=8$, $B(E,F)=4=B(F,E)$ e demais entradas nulas, com determinante $-128\ne0$, atestando a semissimplicidade.

**Esboço da demonstração.** A invariância decorre da identidade do traço $\operatorname{tr}(ABC)=\operatorname{tr}(BCA)$ aplicada à identidade de Jacobi para $\operatorname{ad}$: $\operatorname{ad}_{[X,Y]}=[\operatorname{ad}_X,\operatorname{ad}_Y]$, de modo que deslocar o comutador dentro do traço o move para o outro argumento. A simetria decorre da ciclicidade do traço. Para o enunciado sobre o radical, a série derivada do radical é um ideal solúvel; a forma traço de um ideal solúvel é nilpotente em uma base adequada pelo teorema de Lie sobre triangularização sobre um fecho algébrico, de modo que seu radical está contido no radical de $B$. Reciprocamente, se o radical de $B$ é não nulo, seja $I$ o maior ideal isotrópico para a propriedade de invariância; então $I$ é solúvel pelo outro critério de Cartan, logo $\mathfrak g$ não é semissimples. Na base $(H,E,F)$ de $\mathfrak{sl}(2,\mathbb R)$, a comutação direta de matrizes dá $\operatorname{ad}_H$ diagonal com entradas $0,2,-2$, enquanto $\operatorname{ad}_E$ e $\operatorname{ad}_F$ são matrizes elementares nilpotentes; calcular os traços dos produtos fornece $B(H,H)=8$, $B(E,F)=4$ e determinante $-128$.

## Exemplo resolvido

Em $\mathfrak{sl}(2,\mathbb R)$ seja $H_a=\operatorname{diag}(a,-a)$. Então $H_a^2=\operatorname{diag}(a^2,a^2)$ tem traço $2a^2$, logo
$$B(H_a,H_a)=4\operatorname{tr}(H_a^2)=4\cdot2a^2=8a^2.$$
Para $a=3$ isso é $8\cdot9=72$. Para $\mathfrak{su}(3)$ o coeficiente $2n$ dá $2\cdot3=6$ em $B(X,Y)=6\operatorname{tr}(XY)$. Se uma álgebra de Lie de dimensão 5 tem radical de Killing de dimensão 2, o posto de sua forma de Killing é $5-2=3$.

## Contraexemplo

A álgebra de Lie de Heisenberg de dimensão $2k+1$ é nilpotente e tem forma de Killing identicamente nula: todo $\operatorname{ad}_X$ é nilpotente, e o traço de um produto de operadores nilpotentes em uma base adequada se anula. Portanto sua forma de Killing é completamente degenerada ainda que a álgebra seja não abeliana, de modo que a não degenerescência não pode ser substituída por apenas verificar que o colchete é não nulo. A álgebra de Lie abeliana $\mathbb R^n$ também tem forma de Killing nula.

## Erros comuns

Uma forma de Killing não degenerada é equivalente à semissimplicidade em característica zero, não à simplicidade; uma soma direta de álgebras de Lie simples é semissimples com forma de Killing não degenerada. Além disso, a forma de Killing não precisa ser definida positiva em uma álgebra de Lie real; formas reais compactas têm forma de Killing definida negativa, enquanto formas reais não compactas têm assinatura indefinida.

## Conceitos relacionados

Baseia-se na representação adjunta e em álgebras de Lie. Conduz aos critérios de Cartan, às decomposições em espaços de raízes e à classificação das álgebras de Lie semissimples.
