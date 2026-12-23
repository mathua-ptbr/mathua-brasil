> Conteúdo obtido de [ORCCA](https://pcc.edu/orcca) (Open Resources for Community College Algebra), CC BY 4.0

# Multiplicação de Polinômios

Anteriormente, na seção , aprendemos como multiplicar dois monômios entre si (como $4xy\cdot3x^2$). E na seção , aprendemos como adicionar e subtrair polinômios mesmo quando há mais de um termo (como $(4x^2-3x)+(5x^2+x-2)$). Nesta seção, aprenderemos como *multiplicar* polinômios com *mais de um* termo.

**Exemplo**

Receita

Avery é dona de uma empresa local de geleias orgânicas que atualmente vende cerca de 1500 potes por mês a um preço de $$\$13$$ por pote. Avery descobriu que, a cada vez que aumentar o preço de um pote em 25 centavos, venderá 50 potes de geleia a menos por mês.

Em geral, a receita dessa empresa pode ser calculada multiplicando o preço por pote pelo número total de potes de geleia vendidos. Se deixarmos $x$ representar o número de vezes que o preço foi aumentado em 25 centavos, então o preço será $13+0{,}25x$.

Ao mesmo tempo, o número de potes que a empresa vende será os 1500 que ela vende atualmente por mês, menos 50 vezes $x$. Isso nos dá a expressão $1500-50x$ para representar quantos potes a empresa venderá após aumentar o preço $x$ vezes.

Combinando essas expressões, podemos escrever uma fórmula para o modelo de receita:

$$
\begin{aligned}\text{receita} &= \left(\text{preço por item}\right)\times\left(\text{número de itens vendidos}\right) \\ R &= \left(13+0{,}25x\right)\left(1500-50x\right)\end{aligned}
$$

Para simplificar a expressão $\left(13+0{,}25x\right)\left(1500-50x\right)$, precisaremos multiplicar $13+0{,}25x$ por $1500-50x$. Nesta seção, aprenderemos como fazer isso.

## Revisão da Propriedade Distributiva

A multiplicação de polinômios baseia-se na   , e também pode basear-se nas  propriedades dos expoentes . Quando multiplicamos um monômio por um binômio, podemos distribuir o monômio a cada termo do binômio. Por exemplo,

$$
\begin{aligned}\highlight{-4x}(3x^2+5) &= \multiplyleft{(-4x)}\left(3x^2\right)+\multiplyleft{(-4x)}(5) \\ &=-12x^3-20x\end{aligned}
$$

**Exemplo**

O comprimento de um retângulo é 4 metros maior que sua largura. Suponha que sua largura seja $w$ metros. Use um polinômio simplificado para modelar a área do retângulo em termos de $w$ como a única variável.

Como o comprimento do retângulo é 4 metros maior que sua largura, podemos modelar seu comprimento como $w+4$ metros.

A área do retângulo seria:

$$
\begin{aligned}A&=\ell w \\ &=(w+4)w \\ &=w^2+4w\end{aligned}
$$

A área do retângulo pode ser modelada por $w^2+4w$ metros quadrados.

Na segunda linha do cálculo acima, reconhecemos que $(w+4)w$ é o mesmo que $w(w+4)$. Quer o $w$ seja escrito antes ou depois do binômio, ainda podemos distribuir o $w$ para simplificar o produto.

**Exercício**

A propriedade distributiva pode ser compreendida visualmente com um *retângulo genérico*.

*Um Retângulo Genérico Modelando $2x(3x+4)$*

O retângulo grande é composto por dois retângulos menores. A área do retângulo grande é $2x(3x+4)$, e a soma desses dois retângulos menores é $2x\cdot3x+2x\cdot4$. Como a soma das áreas desses dois retângulos menores é igual à área do retângulo maior, temos:

$$
\begin{aligned}2x(3x+4) &= 2x\cdot3x+2x\cdot4 \\ &= 6x^2+8x\end{aligned}
$$

Retângulos genéricos podem ser usados para visualizar a multiplicação de polinômios.

## Multiplicação de Binômios

### Multiplicação de Binômios Usando Distribuição

Quer estejamos multiplicando um monômio por um polinômio ou dois polinômios maiores entre si, o primeiro passo ainda se baseia na   . Começaremos multiplicando dois binômios e depois passaremos a exemplos com polinômios maiores.

Sabemos que podemos distribuir o 3 em $(x+2)3$ para obter $(x+2)\multiplyright{3}=x\multiplyright{3}+2\multiplyright{3}$. Na verdade, podemos distribuir *qualquer coisa* por $(x+2)$ se ela estiver sendo multiplicada. Por exemplo:

$$
 (x+2)\cat=x\cdot \cat + 2\cdot \cat 
$$

Tendo isso em mente, podemos multiplicar $(x+2)(x+3)$ distribuindo o $(x+3)$ por $(x+2)$. Pense em $(x+3)$ como o gato.

$$
 (x+2)\highlight{(x+3)} = x\highlight{(x+3)} + 2\highlight{(x+3)} 
$$

Para continuar, distribua mais:

$$
\begin{aligned}(x+2)\highlight{(x+3)} &= x\highlight{(x+3)} + 2\highlight{(x+3)} \\ &= x \cdot \highlight{x} + x \cdot \highlight{3} + 2 \cdot \highlight{x} + 2 \cdot \highlight{3} \\ &=x^2+3x+2x+6 \\ &=x^2+5x+6\end{aligned}
$$

Para multiplicar um binômio por outro binômio, simplesmente usamos a distribuição duas vezes e depois simplificamos os termos resultantes. (A multiplicação de quaisquer dois polinômios pode ser feita usando esses mesmos passos. Voltaremos a essa ideia mais adiante nesta seção.)

### Multiplicação de Binômios Usando

Em vez de usar duas aplicações da propriedade distributiva, as pessoas costumam memorizar um atalho usando a sigla . As letras referem-se aos pares de termos de cada binômio que acabam sendo multiplicados entre si.

Se observarmos mais de perto o exemplo que acabamos de completar, $(x+2)(x+3)$, podemos destacar como o processo  funciona.  é a sigla para "First, Outer, Inner, Last" (Primeiro, Externo, Interno, Último).

$$
\begin{aligned}(x+2)(x+3)&= (\overbrace{{x} \stackrel{}{\cdot} {x}}^{\text{F}}) + (\overbrace{{3} \stackrel{}{\cdot} {x}}^{\text{O}}) + (\overbrace{{2} \stackrel{}{\cdot} {x}}^{\text{I}}) + (\overbrace{{2} \stackrel{}{\cdot} {3}}^{\text{L}}) \\ &=x^2+3x+2x+6 \\ &=x^2+5x+6\end{aligned}
$$



*Usando o Método  para multiplicar $(x+2)(x+3)$*

### Multiplicação de Binômios Usando Retângulos Genéricos

Poderíamos abordar esse mesmo exemplo usando o método dos retângulos genéricos. Para usar retângulos genéricos, tratamos $x+2$ como a base de um retângulo, dividida em $x$ e 2. Da mesma forma, tratamos $x+3$ como a altura, dividida em $x$ e 3. Seu produto, $(x+2)(x+3)$, representa a área do retângulo grande.

*Montando Retângulos Genéricos para Multiplicar $(x+2)(x+3)$*

O retângulo grande é composto por quatro retângulos menores. Podemos encontrar a área de cada retângulo pequeno no próximo diagrama com a fórmula da área de um retângulo: $\text{área}=\text{base}\cdot\text{altura}$.

*Usando Retângulos Genéricos para Multiplicar $(x+2)(x+3)$*

Para terminar de encontrar esse produto, somamos as áreas dos quatro retângulos menores:

$$
\begin{aligned}(x+2)(x+3)&=x^2+3x+2x+6 \\ &=x^2+5x+6\end{aligned}
$$

Observe que as áreas dos quatro retângulos menores são exatamente iguais aos quatro termos que obtivemos usando a distribuição, que também são os mesmos quatro termos que vieram do método . O método  e a abordagem dos retângulos genéricos são apenas maneiras diferentes de representar a distribuição.

**Exemplo**

Multiplique $(2x-3y)(4x-5y)$ usando a distribuição.

Primeiro distribuímos o segundo binômio por $(2x-3y)$. Depois distribuímos novamente e simplificamos os termos que restarem.

$$
\begin{aligned}(2x-3y)\highlight{(4x-5y)}&=2x\highlight{(4x-5y)}-3y\highlight{(4x-5y)} \\ &=8x^2-10xy-12xy+15y^2 \\ &=8x^2-22xy+15y^2\end{aligned}
$$

**Exemplo**

Multiplique $(2x-3y)(4x-5y)$ usando .

Primeiro, Externo, Interno, Último: seja com setas no papel ou mentalmente em nossa cabeça, vamos parear os termos de cada fator e multiplicar esses pares entre si.

$$
\begin{aligned}(2x-3y)(4x-5y)&= (\overbrace{{\stackrel{}{2x}}\cdot{4x}}^{\large\text{F}})+ (\overbrace{{\stackrel{}{2x}}\cdot{(-5y)}}^{\large\text{O}})+ (\overbrace{{\stackrel{}{-3y}}\cdot{4x}}^{\large\text{I}})+ (\overbrace{{\stackrel{}{-3y}}\cdot{(-5y}}^{\large\text{L}}) \\ &=8x^2-10xy-12xy+15y^2 \\ &=8x^2-22xy+15y^2\end{aligned}
$$

**Exemplo**

Multiplique $(2x-3y)(4x-5y)$ usando retângulos genéricos.

Começamos desenhando quatro retângulos e marcando suas bases e alturas com os termos dos binômios dados:

*Montando Retângulos Genéricos para Multiplicar $(2x-3y)(4x-5y)$*

Em seguida, calculamos a área de cada retângulo interno multiplicando sua base pela sua altura:

*Usando Retângulos Genéricos para Multiplicar $(2x-3y)(4x-5y)$*

Por fim, somamos todas as áreas dos retângulos internos para encontrar o produto:

$$
\begin{aligned}(2x-3y)(4x-5y)&=8x^2-10xy-12xy+15y^2 \\ &=8x^2-22xy+15y^2\end{aligned}
$$

**Exemplo**

Multiplique e simplifique a fórmula da receita da geleia orgânica de Avery, $R$ (em dólares), do  exemplo . Naquele exemplo, $R=(13+0{,}25x)(1500-50x)$ e $x$ representa o número de vezes que ela aumentou o preço em 25 centavos.

Para multiplicar isso, usaremos :

$$
\begin{aligned}R &= \left(13+0{,}25x\right)\left(1500-50x\right) \\ &= \left(13\cdot1500\right) - \left(13 \cdot 50x \right) + \left( 0{,}25x \cdot 1500 \right) - \left( 0{,}25x \cdot 50x \right) \\ &= 19500 - 650x + 375x - 12{,}5x^2 \\ &= -12{,}5x^2 - 275x + 19500\end{aligned}
$$

Agora temos uma fórmula para a receita de Avery com base em quantas vezes ela aumenta o preço. Se quiséssemos, poderíamos estudar mais essa fórmula para encontrar maneiras de maximizar essa receita.

**Exemplo**

Tyrone é um artista e vende cada uma de suas pinturas por $$\$200$$. Atualmente, ele consegue vender 100 pinturas por ano. Então sua receita anual com a venda de pinturas é $$\$200\cdot100=\$20000$$. Ele planeja aumentar o preço. No entanto, a cada aumento de \$20 no preço, seus clientes comprarão 5 pinturas a menos por ano.

Suponha que Tyrone aumente o preço de suas pinturas $x$ vezes, cada vez em \$20. Use um polinômio expandido para representar sua nova receita anual.

Atualmente, cada pintura custa \$200. Após aumentar o preço $x$ vezes, cada vez em \$20, o novo preço de cada pintura seria $200+20x$ dólares.

Atualmente, Tyrone vende 100 pinturas por ano. Após aumentar o preço $x$ vezes, vendendo 5 pinturas a menos a cada vez, ele acabaria vendendo $100-5x$ pinturas por ano.

Sua receita anual pode ser calculada multiplicando o preço de cada pintura pelo número de pinturas que ele venderia:

$$
\begin{aligned}\text{receita anual}&=(\text{preço})(\text{número de vendas}) \\ &=(200+20x)(100-5x) \\ &=200(100)+200(-5x)+20x(100)+20x(-5x) \\ &=20000-1000x+2000x-100x^2 \\ &=-100x^2+1000x+20000\end{aligned}
$$

Após aumentar o preço $x$ vezes, cada vez em \$20, a receita anual de Tyrone com pinturas seria $-100x^2+1000x+20000$ dólares.

**Exemplo**

O que aconteceria se precisássemos multiplicar dois binômios, mas também houvesse um monômio na frente? Qual é o resultado de $3(x + 2)(2x + 5)$?

Recomendamos focar primeiro nos dois binômios. Podemos multiplicá-los usando  mesmo que estejam escritos por último no produto.

$$
\begin{aligned}3(x + 2)(2x + 5) &= 3\left(2x^2 + 5x + 4x + 10\right) \\ &= 3\left(2x^2 + 9x + 10\right)\end{aligned}
$$

Agora podemos completar a multiplicação apenas distribuindo esse 3.

$$
\begin{aligned}3(x + 2)(2x + 5) &= 6x^2 + 27x + 30\end{aligned}
$$

## Multiplicação de Polinômios Maiores que Binômios

Para multiplicar polinômios que têm mais de dois termos, podemos usar distribuição repetida e multiplicação de monômios. Quer estejamos trabalhando com binômios, trinômios ou até polinômios maiores, o processo é fundamentalmente o mesmo.

**Exemplo**

Multiplique $\left( x+5 \right)\left( x^2-4x+6 \right)$.

Podemos abordar esse produto usando distribuição ou retângulos genéricos. Não podemos usar o método  porque haverá mais de quatro partes. No entanto, ainda pode ser útil desenhar setas para os seis pares de produtos que ocorrerão.

*Multiplique Cada Termo por Cada Termo*

Começamos distribuindo por $\left(x^2-4x+6 \right)$, depois realizamos uma segunda etapa de distribuição e, em seguida, combinamos os termos semelhantes.

$$
\begin{aligned}\left(x+5\right)\highlight{\left( x^2-4x+6 \right)}&= x\highlight{\left( x^2-4x+6 \right)}+5\highlight{\left( x^2-4x+6 \right)} \\ &= x\cdot \highlight{x^2} - x\cdot \highlight{4x} +x\cdot \highlight{6}+5\cdot \highlight{x^2} - 5\cdot \highlight{4x} +5\cdot \highlight{6} \\ &= x^3 -4x^2 +6x +5x^2 -20x +30 \\ &= x^3+x^2-14x+30\end{aligned}
$$

**Exercício**

##

**Exercício**

Descreva três maneiras pelas quais você poderia multiplicar $(x+3)(2x+5)$.

**Exercício**

Se você multiplicasse $(a+b+c)(d+e+f+g)$, quantos termos haveria? (Tente responder sem realmente escrever todos eles.)

##
