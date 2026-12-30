# Fórmula de Baker-Campbell-Hausdorff

A fórmula de Baker-Campbell-Hausdorff expressa o produto de duas exponenciais como a exponencial de uma série de Lie na álgebra. Seus comutadores nulos fazem a série truncar em álgebras nilpotentes e produzem a lei de grupo local.

## Definição

Para elementos $X,Y$ de uma álgebra de Lie real de dimensão finita, a fórmula de Baker-Campbell-Hausdorff fornece $Z=\log(\exp X\exp Y)$ como uma série de Lie formal
$$Z=X+Y+\frac12[X,Y]+\frac1{12}[X,[X,Y]]-\frac1{12}[Y,[X,Y]]-\frac1{24}[Y,[X,[X,Y]]]+\cdots.$$
A série converge quando $X$ e $Y$ são suficientemente pequenos em norma e define a lei de multiplicação local do grupo de Lie simplesmente conexo. Ela é natural sob homomorfismos de álgebras de Lie. Se a álgebra de Lie é nilpotente de classe de nilpotência $k$, então todos os colchetes de comprimento maior que $k$ se anulam e a série BCH é um polinômio finito contendo termos de Lie homogêneos apenas nos graus $1,\dots,k$. Se $[X,Y]$ é central, todos os colchetes de comprimento pelo menos três envolvendo $[X,Y]$ se anulam e
$$\log(\exp X\exp Y)=X+Y+\frac12[X,Y].$$

## Teorema e demonstração

**Teorema.** Para uma álgebra de Lie nilpotente de classe $k$, a série BCH termina no grau $k$ e define uma lei de grupo polinomial sobre o espaço vetorial subjacente. Se $[X,Y]=Z$ é central, então
$$\exp(X)\exp(Y)=\exp\left(X+Y+\frac12Z\right)$$
e, consequentemente, $\exp(X)\exp(Y)=\exp(Y)\exp(X)$ exatamente quando $Z=0$. Em geral, a expansão não é um polinômio finito; os coeficientes são números racionais universais determinados pela identidade de Jacobi e pela associatividade desejada da lei de grupo local.

**Esboço da demonstração.** A identidade $e^Xe^Y=e^Z$ pode ser diferenciada em relação a um parâmetro para obter uma EDO para $Z(t)=\log(e^{tX}e^Y)$; expandindo a solução em potências de $t$ e usando a identidade $\operatorname{ad}_X\operatorname{ad}_Y-\operatorname{ad}_Y\operatorname{ad}_X=\operatorname{ad}_{[X,Y]}$, obtêm-se os termos de grau dois e grau três com seus coeficientes racionais universais $1/2,1/12,-1/12$. A nilpotência de classe $k$ elimina todos os colchetes iterados de comprimento maior que $k$, de modo que restam apenas finitos graus. Para $[X,Y]=Z$ central, todo colchete envolvendo $Z$ e qualquer elemento é zero porque $Z$ é central; assim, os termos de grau três e superiores se anulam e a série trunca em $X+Y+\frac12Z$. A associatividade da lei local é equivalente à identidade de Jacobi, que também garante que a fórmula truncada define um grupo de Lie quando aplicada a todos os $X,Y$ em uma álgebra nilpotente.

## Exemplo resolvido

Em uma álgebra de Lie com $[X,Y]=Z$ central, a fórmula BCH fornece
$$\log(\exp(sX)\exp(tY))=sX+tY+\frac{st}{2}Z.$$
Se $[X,Y]=3Z$ com $Z$ central, e $s=2$, $t=5$, então $[sX,tY]=10[X,Y]=30Z$, de modo que o termo da metade contribui com $15Z$ e o coeficiente $c$ em $(c/2)Z$ é $c=30$. Para os termos de grau três da BCH, se $[X,Z]=7$ e $[Y,Z]=4$ como coeficientes de um vetor central $W$, então doze vezes o coeficiente de grau três é $7-4=3$, já que os termos são $\frac1{12}[X,Z]-\frac1{12}[Y,Z]$.

## Contraexemplo

Para matrizes que não comutam, $e^Xe^Y\ne e^{X+Y}$ em geral; nem mesmo a correção de segunda ordem é sempre suficiente, pois colchetes de ordem superior como $[Y,[X,[X,Y]]]$ podem ser não nulos. Em $\mathfrak{sl}(2,\mathbb R)$ com $X=\begin{pmatrix}0&1\\0&0\end{pmatrix}$ e $Y=\begin{pmatrix}0&0\\1&0\end{pmatrix}$, o comutador $[X,Y]=\operatorname{diag}(1,-1)$ não é central, e os termos de grau três e superiores da BCH contribuem. Além disso, a série BCH pode divergir para $X,Y$ grandes em uma álgebra de Lie não nilpotente, de modo que a fórmula é local nesse caso.

## Erros comuns

A BCH nem sempre é um polinômio finito; ela termina para álgebras de Lie nilpotentes ou quando os colchetes se anulam, mas em geral é uma série infinita convergente próxima de zero. A ordem do colchete em $\log(e^Xe^Y)$ importa: substituir $X,Y$ por $Y,X$ muda o sinal do termo $\frac12[X,Y]$, e a convenção para o logaritmo determina todos os sinais.

## Conceitos relacionados

Baseia-se na exponencial de grupo de Lie e em álgebras de Lie. É usada em construções do teorema de Lie, na geometria de grupos nilpotentes e em expansões de comutadores da mecânica quântica.
