> Conteúdo obtido de [ORCCA](https://pcc.edu/orcca) (Open Resources for Community College Algebra), CC BY 4.0

# Fatoração de Polinômios Especiais

Certos polinômios têm padrões que você pode treinar para reconhecer. E quando eles apresentam esses padrões, existem fórmulas que você pode usar para fatorá-los, muito mais rapidamente do que usando as técnicas da Seção  e da Seção .

## Diferença de Quadrados

Se $b$ é algum número inteiro positivo, então, ao multiplicar $(x-b)(x+b)$:

$$
\begin{aligned}(x-b)(x+b)&=x^2-bx+bx-b^2 \\ &=x^2-b^2\end{aligned}
$$

. O $-bx$ e o $+bx$ se cancelam. Então isso nos diz que

$$
 x^2-b^2=(x-b)(x+b) 
$$

. E assim, se em algum momento encontrarmos um polinômio da forma $x^2-b^2$ (uma "diferença de quadrados"), temos uma fórmula rápida para fatorá-lo. Basta identificar quem é "$b$" e usá-lo em $(x-b)(x+b)$.

Para usar essa fórmula, é importante reconhecer quais números são quadrados perfeitos, como na  Figura .

**Exemplo**

Fatore $x^2-16$.

O "16" que está sendo subtraído aqui é um quadrado perfeito. Ele é o mesmo que $4^2$. Então podemos tomar $b=4$ e escrever:

$$
\begin{aligned}x^2-16&=(x-b)(x+b) \\ &=(x-4)(x+4)\end{aligned}
$$

**Exercício**

Tente fatorar um você mesmo:

Podemos fazer um pouco melhor. Não há nada de especial em começar com "$x^2$" nesses exemplos. Com toda a generalidade:

**Fato**

A Fórmula da Diferença de Quadrados

Se $A$ e $B$ são quaisquer expressões algébricas, então:

$$
 A^2 - B^2 = (A-B)(A+B) 
$$

.

**Exemplo**

Fatore $1-p^2$.

O "1" no início dessa expressão é um quadrado perfeito; ele é o mesmo que $1^2$. O "$p^2$" que está sendo subtraído aqui também é um quadrado perfeito. Podemos tomar $A=1$ e $B=p$, e usar   :

$$
\begin{aligned}1-p^2&=(A-B)(A+B) \\ &=(1-p)(1+p)\end{aligned}
$$

**Exemplo**

Fatore $m^2n^2-4$.

O "$m^2n^2$" no início dessa expressão é um quadrado perfeito? Pelas propriedades dos expoentes, ele é o mesmo que $(mn)^2$, então sim, é um quadrado perfeito e podemos tomar $A=mn$. O "4" que está sendo subtraído aqui também é um quadrado perfeito. Podemos tomar $B=2$.    nos diz:

$$
\begin{aligned}m^2n^2-4&=(A-B)(A+B) \\ &=(mn-2)(mn+2)\end{aligned}
$$

**Exercício**

Tente fatorar um você mesmo:

**Exemplo**

Fatore $x^6-9$.

O "$x^6$" no início dessa expressão é um quadrado perfeito? Pode parecer uma *sexta* potência, mas também é um quadrado perfeito, porque podemos escrever $x^6=\left(x^3\right)^2$. Então podemos tomar $A=x^3$. O "9" que está sendo subtraído aqui também é um quadrado perfeito. Podemos tomar $B=3$.    nos diz:

$$
\begin{aligned}x^6-9&=(A-B)(A+B) \\ &=(x^3-3)(x^3+3)\end{aligned}
$$

**Aviso**

É um erro comum escrever algo como $x^2+16=(x+4)(x-4)$. Isso não é o que    permite fazer, e isso é, de fato, incorreto. O problema é que $x^2+16$ é uma *soma* de quadrados, não uma *diferença*. E acontece que $x^2+16$ é, na verdade, primo. De fato, qualquer soma de quadrados sem um fator comum será sempre prima.

## Trinômios Quadrados Perfeitos

Se expandirmos $(A+B)^2$:

$$
\begin{aligned}(A+B)^2&=(A+B)(A+B) \\ &=A^2+BA+AB+B^2 \\ &=A^2+2AB+B^2\end{aligned}
$$

. O $BA$ e o $AB$ são iguais entre si e se dobram quando somados. Então isso nos diz que

$$
 A^2+2AB+B^2=(A+B)^2 
$$

. E assim, se em algum momento encontrarmos um polinômio da forma $A^2+2AB+B^2$ (um "trinômio quadrado perfeito"), temos uma fórmula rápida para fatorá-lo.

A parte difícil é reconhecer quando um trinômio que você encontrou está nessa forma especial. Pergunte a si mesmo:

1. O primeiro e o último termos são quadrados perfeitos? Se sim, anote quais seriam $A$ e $B$.
2. Quando você multiplica 2 pelo que você anotou para $A$ e $B$, isto é, $2AB$, você obtém o termo do meio? Se você tiver esse termo do meio exatamente, então seu polinômio se fatora como $(A+B)^2$. Se o termo do meio for o negativo de $2AB$, então o sinal do seu $B$ pode ser invertido, e seu polinômio se fatora como $(A-B)^2$.

**Fato**

A Fórmula do Trinômio Quadrado Perfeito

Se $A$ e $B$ são quaisquer expressões algébricas, então:

$$
\begin{aligned}A^2+2AB+B^2 &= (A+B)^2&&\text{e}& A^2-2AB+B^2 &= (A-B)^2\end{aligned}
$$

**Exemplo**

Fatore $x^2+6x+9$.

O primeiro termo, $x^2$, é claramente um quadrado perfeito. Então poderíamos tomar $A=x$. O último termo, 9, também é um quadrado perfeito, pois é igual a $3^2$. Então poderíamos tomar $B=3$. Agora multiplicamos $2AB=2\cdot x\cdot3$, e o resultado é $6x$. Esse é o termo do meio, que é o que esperamos ver.

Então podemos usar   :

$$
\begin{aligned}x^2+6x+9&=(A+B)^2 \\ &=(x+3)^2\end{aligned}
$$

**Exemplo**

Fatore $4x^2-20xy+25y^2$.

O primeiro termo, $4x^2$, é um quadrado perfeito, pois é igual a $(2x)^2$. Então poderíamos tomar $A=2x$. O último termo, $25y^2$, também é um quadrado perfeito, pois é igual a $(5y)^2$. Então poderíamos tomar $B=5y$. Agora multiplicamos $2AB=2\cdot (2x)\cdot(5y)$, e o resultado é $20xy$. Esse é o *negativo* do termo do meio, com o que podemos trabalhar. A forma fatorada será $(A-B)^2$ em vez de $(A+B)^2$.

Então podemos usar   :

$$
\begin{aligned}4x^2-20xy+25y^2&=(A-B)^2 \\ &=(2x-5y)^2\end{aligned}
$$

**Exercício**

Tente fatorar um você mesmo:

**Aviso**

Não basta apenas ver que o primeiro e o último termos são quadrados perfeitos. Por exemplo, $9x^2+10x+25$ tem seu primeiro termo igual a $(3x)^2$ e seu último termo igual a $5^2$. Mas quando você examina $2\cdot(3x)\cdot5$, o resultado é $30x$, *não* é igual ao termo do meio. Então    não se aplica aqui. De fato, esse polinômio não se fatora de modo algum.

**Observação**

Para fatorar esses trinômios quadrados perfeitos, nós *poderíamos* usar métodos da Seção  e da Seção . Como exercício para você mesmo, tente fatorar cada um dos três exemplos anteriores usando esses métodos. A vantagem de usar    é que ela é muito mais rápida. Com um pouco de prática, todo o trabalho para usá-la pode ser feito mentalmente.

## Fatoração em Etapas

Às vezes, fatorar um polinômio exigirá duas ou mais "etapas". Você pode usar um dos padrões especiais para fatorar algo em dois fatores, e então esses fatores podem se fatorar ainda mais. Quando a tarefa é *fatorar* um polinômio, a intenção é que você o fatore *completamente*, decompondo as partes em partes ainda menores quando isso for possível.

**Exemplo**

Coloque em evidência qualquer fator comum

Fatore $12z^3-27z$.

Os dois termos desse polinômio têm máximo divisor comum $3z$, então o primeiro passo na fatoração deve ser colocá-lo em evidência:

$$
 3z\left(4z^2-9\right) 
$$

. Agora temos dois fatores. Não há nada que possamos fazer com $3z$, mas devemos perguntar se $\left(4z^2-9\right)$ pode se fatorar mais. E, de fato, isso é uma diferença de quadrados. Então podemos aplicar   . O processo completo seria:

$$
\begin{aligned}12z^3-27z&=3z\left(4z^2-9\right) \\ &=3z(2z-3)(2z+3)\end{aligned}
$$

**Exemplo**

Reconheça um *segundo* padrão especial

Fatore $p^4-1$.

Como $p^4$ é o mesmo que $\left(p^2\right)^2$, temos aqui uma diferença de quadrados. Podemos aplicar   :

$$
\begin{aligned}p^4-1&=\left(p^2-1\right)\left(p^2+1\right) \\ \phantom{p^4-1}&=(p-1)(p+1)\left(p^2+1\right)\end{aligned}
$$

**Exemplo**

Fatore $32x^6y^2-48x^5y+18x^4$.

O primeiro passo para fatorar qualquer polinômio é colocar o fator comum em evidência, se possível. Para esse trinômio, o fator comum é $2x^4$, então escrevemos

$$
 32x^6y^2-48x^5y+18x^4=2x^4(16x^2y^2-24xy+9) 
$$

.

Os números quadrados 16 e 9 em $16x^2y^2-24xy+9$ sugerem que talvez possamos usar   . Tomando $A=4xy$ e $B=3$, multiplicamos $2AB=2\cdot(4xy)\cdot 3$. O resultado é $24xy$, que é o negativo do nosso termo do meio. Então o processo completo é:

$$
\begin{aligned}32x^6y^2-48x^5y+18x^4&=2x^4(16x^2y^2-24xy+9) \\ &=2x^4(4xy-3)^2\end{aligned}
$$

##

**Exercício**

Descreva dois padrões especiais nos quais é possível memorizar um atalho rápido de fatoração, como discutido nesta seção.

##
