> Conteúdo obtido de [ORCCA](https://pcc.edu/orcca) (Open Resources for Community College Algebra), CC BY 4.0

# Introdução às Regras de Expoentes

Nesta seção, examinamos algumas propriedades dos expoentes que podemos usar ao simplificar expressões que envolvem multiplicação e expoentes.

## Noções Básicas de Expoentes

Antes de discutirmos qualquer regra de expoentes, vamos relembrar os fundamentos dos expoentes. Ao trabalhar com expressões com expoentes, temos o seguinte vocabulário:

$$
 \text{base}^{\text{expoente}} = \text{potência} 
$$

Por exemplo, quando calculamos $8^{2} = 64$, a *base* é 8, o *expoente* é 2, e a expressão $8^{2}$ é chamada de 2ª *potência* de 8.

Os expoentes indicam multiplicação repetida. Quando o expoente é um número inteiro positivo, a potência pode ser reescrita como multiplicação repetida da base. Por exemplo, a 4ª potência de 3 pode ser escrita como 4 fatores de 3 assim:

$$
 3^{4} = 3 \cdot 3 \cdot 3 \cdot 3 
$$

## Regras de Expoentes

### Regra do Produto

Se escrevermos $3^5\cdot 3^2$ sem usar expoentes, teríamos:

$$
 3^5 \cdot 3^2 = \left(3 \cdot 3\cdot 3\cdot 3\cdot 3\right) \cdot \left(3 \cdot 3\right) 
$$

Se então contarmos quantos 3 estão sendo multiplicados juntos, descobrimos que temos $5+2=7$, um total de sete 3. Então $3^5\cdot 3^2$ simplifica assim:

$$
\begin{aligned}3^5\cdot 3^2 &= 3^{5+2} \\ &= 3^7\end{aligned}
$$

**Exemplo**

Simplifique $x^2\cdot x^3$.

Para simplificar $x^2\cdot x^3$, escrevemos isso na forma expandida, como um produto de $x$, e temos

$$
\begin{aligned}x^2\cdot x^3 &=(x\cdot x)(x \cdot x \cdot x) \\ &=x\cdot x\cdot x \cdot x \cdot x \\ &=x^5\end{aligned}
$$

Observe que obtivemos o expoente 5 somando 2 e 3.

Isso demonstra nossa primeira regra de expoentes, a *Regra do Produto*: ao multiplicar duas expressões que têm a mesma base, podemos simplificar o produto somando os expoentes.

$$
 x^m \cdot x^n = x^{m+n} 
$$

**Exercício**

Lembre-se de que $x=x^1$. É útil lembrar disso ao multiplicar certas expressões entre si.

**Exemplo**

Multiplique $x(x^3+2)$ usando a propriedade distributiva.

De acordo com a propriedade distributiva,

$$
 x(x^3+2)=x\cdot x^3 + x\cdot2 
$$

Como podemos simplificar o termo $x\cdot x^3$? É realmente o mesmo que $x^1\cdot x^3$, então, de acordo com a Regra do Produto, é $x^4$. Assim, temos:

$$
\begin{aligned}x(x^3+2)&=x\cdot x^3 + x\cdot2 \\ &=x^4+2x\end{aligned}
$$

### Regra da Potência de uma Potência

Se escrevermos $\left(3^5\right)^2$ sem usar expoentes, teríamos $3^5$ multiplicado por si mesmo:

$$
\begin{aligned}\left(3^5\right)^2 &= \left(3^5\right)\cdot \left(3^5\right) \\ &= \left(3\cdot 3\cdot 3\cdot 3 \cdot 3 \right) \cdot \left(3 \cdot 3\cdot 3\cdot 3\cdot 3\right)\end{aligned}
$$

Se novamente contarmos quantos 3 estão sendo multiplicados, temos um total de dois grupos, cada um com cinco 3. Então teríamos $2\cdot 5=10$ ocorrências de um 3. Assim, $\left(3^5\right)^2$ simplifica assim:

$$
\begin{aligned}\left(3^5\right)^2 &= 3^{2\cdot 5} \\ &= 3^{10}\end{aligned}
$$

**Exemplo**

Simplifique $\left(x^2\right)^3$.

Para simplificar $\left(x^2\right)^3$, escrevemos isso na forma expandida, como um produto de $x$, e temos

$$
\begin{aligned}\left(x^2\right)^3 &=\left(x^2\right) \cdot \left(x^2\right)\cdot\left(x^2\right) \\ &=(x \cdot x)\cdot (x \cdot x)\cdot (x \cdot x) \\ &=x^6\end{aligned}
$$

Observe que obtivemos o expoente 6 multiplicando 2 e 3.

Isso demonstra nossa segunda regra de expoentes, a *Regra da Potência de uma Potência*: quando uma base é elevada a um expoente e essa expressão é elevada a outro expoente, multiplicamos os expoentes.

$$
 \left(x^m\right)^n = x^{m \cdot n} 
$$

**Exercício**

### Regra do Produto Elevado a uma Potência

A terceira regra de expoentes trata de ter uma multiplicação dentro de um par de parênteses e um expoente fora dos parênteses. Se escrevermos $\left(3t\right)^5$ sem usar um expoente, teríamos $3t$ multiplicado por si mesmo cinco vezes:

$$
 (3t)^5= (3t)(3t)(3t)(3t)(3t) 
$$

Lembrando que há multiplicação entre cada 3 e $t$, e multiplicação entre todos os pares de parênteses, podemos reordenar e reagrupar os fatores:

$$
\begin{aligned}\left(3t\right)^5 &= (3\cdot t)\cdot (3\cdot t)\cdot (3\cdot t)\cdot (3\cdot t)\cdot (3\cdot t) \\ &= \left(3\cdot 3\cdot 3\cdot 3\cdot 3 \right) \cdot \left(t \cdot t \cdot t \cdot t \cdot t\right) \\ &= 3^5 t^5\end{aligned}
$$

Poderíamos deixar escrito assim se $3^5$ parecer especialmente grande. Mas se você conseguir calcular $3^5=243$, então talvez uma versão final melhor dessa expressão seja $243t^5$.

Essencialmente aplicamos o expoente externo a cada fator dentro dos parênteses. É importante ver como o expoente 5 se aplicou a *ambos* o 3 *e* o $t$, não apenas ao $t$.

**Exemplo**

Simplifique $(xy)^5$.

Para simplificar $(xy)^5$, escrevemos isso na forma expandida, como um produto de $x$ e $y$, e temos

$$
\begin{aligned}(xy)^5 &=(x \cdot y) \cdot (x \cdot y) \cdot (x \cdot y) \cdot (x \cdot y) \cdot (x \cdot y) \\ &=(x \cdot x \cdot x \cdot x \cdot x) \cdot (y \cdot y \cdot y \cdot y \cdot y) \\ &=x^5 y^5\end{aligned}
$$

Observe que o expoente em $xy$ pode simplesmente ser aplicado tanto a $x$ quanto a $y$.

Isso demonstra nossa terceira regra de expoentes, a *Regra do Produto Elevado a uma Potência*: quando um produto é elevado a um expoente, podemos aplicar o expoente a cada fator do produto.

$$
 \left(x\cdot y\right)^n = x^{n}\cdot y^{n} 
$$

**Exercício**

Resumo das Regras de Expoentes para Multiplicação

- $b^{m} \cdot b^{n} = b^{m+n}$
- $(b^{m})^{n} = b^{m\cdot n}$
- $(bc)^{m} = b^{m} \cdot c^{m}$

Muitos exemplos usarão mais de uma regra de expoentes. Ao decidir com qual regra de expoentes trabalhar primeiro, é importante lembrar que a ordem das operações ainda se aplica.

**Exemplo**

Simplifique as seguintes expressões.

1. $\left(3^7r^5\right)^4$
2. $\left(t^3\right)^2\cdot \left(t^4\right)^5$

1) Como não podemos simplificar nada dentro dos parênteses, começaremos a simplificar esta expressão usando a   . Aplicaremos o expoente externo 4 a cada fator dentro dos parênteses. Em seguida, usaremos a    para concluir o processo de simplificação.
   $$
   \begin{aligned}\left(3^7r^5\right)^4 &= \left(3^7\right)^4 \cdot \left(r^5\right)^4 \\ &= 3^{7\cdot4} \cdot r^{5\cdot 4} \\ &= 3^{28}r^{20}\end{aligned}
   $$
   Observe que $3^{28}$ é grande demais para ser realmente calculado, mesmo com uma calculadora, então o deixamos escrito como $3^{28}$.
2) De acordo com a ordem das operações, devemos primeiro simplificar quaisquer expoentes antes de realizar qualquer multiplicação. Portanto, começaremos a simplificar isso aplicando a    e depois terminaremos usando a   .
   $$
   \begin{aligned}\left(t^3\right)^2\cdot \left(t^4\right)^5 &= t^{3\cdot2}\cdot t^{4\cdot5} \\ &= t^6 \cdot t^{20} \\ &= t^{6+20} \\ &= t^{26}\end{aligned}
   $$

**Observação**

Não podemos simplificar uma expressão como $x^2y^3$ usando a   , pois os fatores $x^2$ e $y^3$ não têm a mesma base.

##

**Exercício**

Quantas regras de expoentes são discutidas nesta seção? Escreva um exemplo de cada regra em ação.

**Exercício**

A ordem das operações diz que as operações dentro dos parênteses devem ter a maior prioridade. Mas com $(5x)^3$, você não pode realmente fazer nada com o 5 e o $x$. Qual regra de expoentes permite contornar a ordem das operações e ainda simplificar um pouco essa expressão?

##
