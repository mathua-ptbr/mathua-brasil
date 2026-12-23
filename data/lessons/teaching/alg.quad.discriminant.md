> Conteúdo obtido de [ORCCA](https://pcc.edu/orcca) (Open Resources for Community College Algebra), CC BY 4.0

# A Fórmula de Bhaskara

Na seção , resolvemos certas equações do 2º grau usando a propriedade da raiz quadrada. Isso funcionava quando as equações estavam no formato adequado, em que era possível usar um radical de raiz quadrada. Agora aprendemos outro método para resolver equações do 2º grau em geral: a fórmula de Bhaskara.

## Resolvendo Equações do 2º Grau com a Fórmula de Bhaskara

A forma geral de uma equação do 2º grau é

$$
 ax^2+bx+c=0 
$$

em que $a$ é um número não nulo.

Quando $b=0$ e a forma da equação é $ax^2+c=0$, podemos simplesmente usar a propriedade da raiz quadrada para resolvê-la, como fizemos com equações desse tipo na seção . Mas será que podemos resolver equações em que $b\neq0$? Um método geral para fazer isso é usar a *fórmula de Bhaskara*.

**Fato**

A Fórmula de Bhaskara

Para qualquer equação do 2º grau $ax^2+bx+c=0$ com $a\neq0$, as soluções são dadas por

$$
 x=\frac{-b\pm\sqrt{b^2-4ac}}{2a} 
$$

Como vimos ao resolver equações do 2º grau na seção , pode haver duas soluções para uma equação do 2º grau. Ambas as soluções estão representadas na fórmula de Bhaskara por causa do símbolo $\pm$. Poderíamos escrever as duas soluções separadamente:

$$
\begin{aligned}x=\frac{-b-\sqrt{b^2-4ac}}{2a}&&\text{ ou }&& x=\frac{-b+\sqrt{b^2-4ac}}{2a}\end{aligned}
$$

Esse método para resolver equações do 2º grau funcionará para resolver *toda* equação do 2º grau. Ele é mais útil quando $b\ne0$.

**Exemplo**

Linh está em uma aula de física que lança uma bola de tênis do alto de um telhado que está a 27,5 metros acima do solo. Eles a lançam diretamente para cima a uma velocidade de 4,4 metros por segundo e medem o tempo que a bola leva para atingir o solo abaixo. Podemos modelar a altura da bola de tênis, $h$, em metros, com a equação do 2º grau $h=-4{,}9t^2+4{,}4t+27{,}5$, em que $x$ representa o tempo em segundos após o lançamento. De acordo com o modelo, quando a bola deve atingir o solo?

O solo tem altura 0 metros, então devemos substituir 0 no lugar de $h$. Isso nos dá a equação do 2º grau:

$$
 0=-4{,}9t^2+4{,}4t+27{,}5 
$$

Não podemos resolver essa equação com a propriedade da raiz quadrada, então usaremos a fórmula de Bhaskara. Primeiro identificamos $\highlight{a=-4{,}9}$, $\highlight{b=4{,}4}$ e $\highlight{c=27{,}5}$, e os substituímos na fórmula de Bhaskara:

$$
\begin{aligned}t&=\frac{-b\pm\sqrt{b^2-4ac}}{2a} \\ t&=\frac{-(\substitute{4{,}4})\pm\sqrt{(\substitute{4{,}4})^2-4(\substitute{-4{,}9})(\substitute{27{,}5})}}{2(\substitute{-4{,}9})} \\ t&=\frac{-4{,}4\pm\sqrt{558{,}36}}{-9{,}8}\end{aligned}
$$

Essas são as soluções exatas, mas, como temos um contexto físico, queremos aproximar as soluções com decimais.

$$
t\approx-1{,}966\qquad\text{ou}\qquad t\approx2{,}866
$$

Não usamos a solução negativa porque um tempo negativo não faz sentido nesse contexto. A bola atingirá o solo aproximadamente 2,866 segundos após ser lançada.

A fórmula de Bhaskara pode ser usada para resolver qualquer equação do 2º grau, mas exige que você se lembre da fórmula corretamente e que identifique corretamente $a$, $b$ e $c$. Além disso, que você não cometa erros aritméticos ao simplificar. Recomendamos que você sempre verifique se poderia usar a propriedade da raiz quadrada antes de usar a fórmula de Bhaskara.

**Exemplo**

Resolva para $x$ em $2x^2-9x+5=0$.

Primeiro, verificamos e vemos que não podemos usar a propriedade da raiz quadrada (porque $b\neq0$), então usaremos a fórmula de Bhaskara. Identificamos $a=2$, $b=-9$ e $c=5$. Substituindo-os na fórmula de Bhaskara:

$$
\begin{aligned}x&=\frac{-b\pm\sqrt{b^2-4ac}}{2a} \\ x&=\frac{-(\substitute{-9})\pm\sqrt{(\substitute{-9})^2-4(\substitute{2})(\substitute{5})}}{2(\substitute{2})} \\ x&=\frac{9\pm\sqrt{81-40}}{4} \\ x&=\frac{9\pm\sqrt{41}}{4}\end{aligned}
$$

Isso está totalmente simplificado porque não podemos simplificar $\sqrt{41}$ nem reduzir a fração. O conjunto solução é $\left\{\frac{9-\sqrt{41}}{4},\frac{9+\sqrt{41}}{4}\right\}$. Neste exercício, não há motivo para aproximar esses valores com decimais.

Quando uma equação do 2º grau não começa na forma geral, devemos convertê-la para a forma geral antes de podermos identificar claramente os valores de $a$, $b$ e $c$.

**Exemplo**

Resolva para $x$ em $x^2=-10x-3$.

Primeiro, convertemos a equação para a forma geral somando $10x$ e 3 a cada lado da equação:

$$
 x^2+10x+3=0 
$$

Em seguida, verificamos que não podemos usar a propriedade da raiz quadrada, então usaremos a fórmula de Bhaskara. Identificamos $a=1$, $b=10$ e $c=3$. Substituindo-os na fórmula de Bhaskara:

$$
\begin{aligned}x&=\frac{-b\pm\sqrt{b^2-4ac}}{2a} \\ x&=\frac{-\substitute{10}\pm\sqrt{(\substitute{10})^2-4(\substitute{1})(\substitute{3})}}{2(\substitute{1})} \\ x&=\frac{-10\pm\sqrt{100-12}}{2} \\ x&=\frac{-10\pm\sqrt{88}}{2}\end{aligned}
$$

Observamos que o radical pode ser simplificado:

$$
\begin{aligned}x&=\frac{-10\pm2\sqrt{22}}{2} \\ x&=\frac{-10}{2}\pm\frac{2\sqrt{22}}{2} \\ x&=-5\pm\sqrt{22}\end{aligned}
$$

O conjunto solução é $\{-5-\sqrt{22}, -5+\sqrt{22}\}$.

**Observação**

As soluções irracionais de equações do 2º grau podem ser verificadas, mas fazer isso às vezes exige muita simplificação e não é mostrado ao longo desta seção. Como exemplo de quanto esforço é necessário para uma verificação direta, vamos verificar a solução $-5+\sqrt{22}$ do exemplo . Precisamos substituir $x$ por $-5+\sqrt{22}$ e verificar que os dois lados da equação são iguais. Essa verificação é mostrada aqui:

$$
\begin{aligned}x^2&=-10x-3 \\ (\substitute{-5+\sqrt{22}})^2&\wonder{=}-10(\substitute{-5+\sqrt{22}})-3 \\ (-5)^2+2(-5)(\sqrt{22})+(\sqrt{22})^2&\wonder{=}-10(-5+\sqrt{22})-3 \\ 25-10\sqrt{22}+22 &\wonder{=}50-10\sqrt{22}-3 \\ 47-10\sqrt{22}&\confirm{=}47-10\sqrt{22}\end{aligned}
$$

Funcionou, e exigiu muito esforço. Como alternativa, poderíamos usar uma calculadora para encontrar $-5+\sqrt{22}\approx-0{,}3096$ e ver se essa aproximação decimal parece estar próxima de funcionar.

$$
\begin{aligned}x^2&=-10x-3 \\ (\substitute{-0{,}3096})^2&\wonder{=}-10(\substitute{-0{,}3096})-3 \\ 0{,}09585216&\wonder{=}0{,}096\end{aligned}
$$

Esses valores são próximos. Assim, com a ajuda de uma calculadora, verificar desse modo pode dar uma confiança razoável de que a solução que encontramos é válida.

O radicando da fórmula de Bhaskara, $b^2-4ac$, é chamado de *discriminante*. Quando ele é um número negativo, a equação do 2º grau não tem solução real.

**Exemplo**

Resolva para $y$ em $y^2-4y+8=0$.

Identifique $a=1$, $b=-4$ e $c=8$. Substitua-os na fórmula de Bhaskara:

$$
\begin{aligned}y&=\frac{-b\pm\sqrt{b^2-4ac}}{2a} \\ &=\frac{-(\substitute{-4})\pm\sqrt{(\substitute{-4})^2-4(\substitute{1})(\substitute{8})}}{2(\substitute{1})} \\ &=\frac{4\pm\sqrt{16-32}}{2} \\ &=\frac{4\pm\sqrt{-16}}{2}\end{aligned}
$$

O discriminante resultou em $-16$, que é negativo. A raiz quadrada de um número negativo não é um número real, então concluiremos que essa equação não tem soluções reais.

## Aplicações

Certos "problemas" levam a uma equação do 2º grau em que a fórmula de Bhaskara pode ser útil.

**Exemplo**

Um retângulo tem 12,7 centímetros a mais de comprimento do que de largura. A área total do retângulo é 152,4 centímetros quadrados. Qual é a largura do retângulo? (Isso está pedindo a dimensão menor.)

A área de um retângulo é dada multiplicando suas duas dimensões. Se deixarmos $w$ representar a largura do retângulo (a dimensão menor), então $w+12{,}7$ é o comprimento, e a área total é $w(w+12{,}7)$. Um diagrama pode ajudar a deixar mais claro o que precisa ser feito.

Então devemos resolver a equação $w(w+12{,}7)=152{,}4$. Após multiplicar e passar para a forma geral, temos $w^2+12{,}7w-152{,}4=0$. Usando a fórmula de Bhaskara:

$$
\begin{aligned}w&=\frac{-b\pm\sqrt{b^2-4ac}}{2a} \\ &=\frac{-12{,}7\pm\sqrt{12{,}7^2-4(1)(-152{,}4)}}{2(1)} \\ &=\frac{-12{,}7\pm\sqrt{770{,}89}}{2} \\ w&\approx-20{,}58\quad\text{ou}\quad w\approx7{,}88\end{aligned}
$$

Apenas a solução $w\approx7{,}88$ faz sentido como largura de um retângulo. Portanto, o retângulo tem cerca de 7,88 centímetros de largura.

**Exercício**

**Exemplo**

Amita tem uma barraca de comida onde vende momo (bolinhos nepaleses). Se ela cobrar $p$ reais por cada momo, ela estima que venderia $80{,}000-20{,}000p$ ao longo de um ano. (Isso reflete como aumentar o preço pode levar menos pessoas a fazer compras.) Qual é o maior preço que Amita poderia definir para terminar com uma receita de $$\$70{,}000$$ no ano? (Observe que receita não é o mesmo que lucro, e não vamos contabilizar as despesas de Amita.)

Se Amita definir o preço em $p$ reais por momo, sua receita total será $(\text{quantidade vendida})\cdot\text{preço}$, que é $(80000-20000p)p$, o que simplifica para $80000p-20000p^2$. Foi pedido que igualássemos isso a 70000.

$$
\begin{aligned}80000p-20000p^2 & = 70000 \\ -20000p^2+80000p-70000 & = 0 \\ -2p^2+8p-7 & = 0\end{aligned}
$$

$$
\begin{aligned}p&=\frac{-b\pm\sqrt{b^2-4ac}}{2a} \\ &=\frac{-8\pm\sqrt{8^2-4(-2)(-7)}}{2(-2)} \\ &=\frac{-8\pm\sqrt{8}}{-4} \\ p\approx& 2{,}71 \quad\text{ou}\quad x\approx1{,}29\end{aligned}
$$

As possíveis soluções são aproximadamente 2,71 e 1,29. Ambas são soluções válidas. Amita pode atingir a receita desejada de $$\$70{,}000$$ definindo o preço por momo em $$\$1{,}29$$ ou $$\$2{,}71$$.

## Equações com Radicais

Às vezes, uma equação com radical dá origem a uma equação do 2º grau, e a fórmula de Bhaskara pode então ser útil.

**Exemplo**

Resolva para $z$ em $\sqrt{z}+2=z$.

Vamos isolar o radical primeiro e, em seguida, elevar ambos os lados ao quadrado.

$$
\begin{aligned}\sqrt{z}+2&=z \\ \sqrt{z}&=z-2 \\ \left(\sqrt{z}\right)^{\highlight{2}}&=(z-2)^{\highlight{2}} \\ z&=z^2-4z+4 \\ 0&=z^2-5z+4 \\ z&=\frac{5\pm\sqrt{(-5)^2-4(1)(4)}}{2} \\ &=\frac{5\pm\sqrt{25-16}}{2} \\ &=\frac{5\pm\sqrt{9}}{2} \\ &=\frac{5\pm3}{2}\end{aligned}
$$

$$
\begin{aligned}z&=\frac{5-3}{2}&\text{ ou }&& z&=\frac{5+3}{2} \\ z&=1&\text{ ou }&& z&=4\end{aligned}
$$

Houve uma etapa nesse processo em que elevamos ambos os lados de uma equação ao quadrado. Elevar ambos os lados de uma equação ao quadrado pode fazer com que equações falsas se tornem verdadeiras. Por exemplo, $-2=2$ é falso, mas se você elevar ambos os lados ao quadrado, então $4=4$ é verdadeiro. Isso significa que, quando um processo de resolução de equações envolve elevar ambos os lados ao quadrado, e terminamos com "soluções" como os dois valores de $z$ acima, eles são apenas soluções *potenciais*. Logicamente, reduzimos a lista de possíveis soluções a apenas esses dois números. Mas precisamos de fato verificar se eles realmente funcionam.

$$
\begin{aligned}\sqrt{\substitute{1}}+2&\wonder{=}1&\sqrt{\substitute{4}}+2&\wonder{=}4 \\ 1+2&\reject{=}1&2+2&\confirm{=}4\end{aligned}
$$

Aconteceu que 1 é uma *solução estranha*, mas 4 é uma solução válida. Portanto, a equação tem uma solução, 4, e o conjunto solução é $\{4\}$.

**Exemplo**

Resolva a equação $\sqrt{2n-6}=1+\sqrt{n-2}$ para $n$.

Não podemos isolar dois radicais ao mesmo tempo. Um dos radicais já está isolado, então simplesmente elevaremos ambos os lados ao quadrado e depois tentaremos organizar o que resta.

$$
\begin{aligned}\sqrt{2n-6}&=1+\sqrt{n-2} \\ \left(\sqrt{2n-6}\right)^{\highlight{2}}&=\left(1+\sqrt{n-2}\right)^{\highlight{2}} \\ 2n-6&=1^2+2\sqrt{n-2}+\left(\sqrt{n-2}\right)^2 \\ 2n-6&=1+2\sqrt{n-2}+n-2 \\ 2n-6&=2\sqrt{n-2}+n-1 \\ n-5&=2\sqrt{n-2} \\ (n-5)^{\highlight{2}}&=\left(2\sqrt{n-2}\right)^{\highlight{2}} \\ n^2-10n+25&=4(n-2) \\ n^2-10n+25&=4n-8 \\ n^2-14n+33&=0\end{aligned}
$$

$$
\begin{aligned}n&=\frac{14\pm\sqrt{14^2-4(1)(33)}}{2} \\ &=\frac{14\pm\sqrt{196-132}}{2} \\ &=\frac{14\pm\sqrt{64}}{2} \\ &=\frac{14\pm8}{2}\end{aligned}
$$

$$
\begin{aligned}n&=\frac{14-8}{2}&\text{ ou }&& n&=\frac{14+8}{2} \\ n&=3&\text{ ou }&& n&=11\end{aligned}
$$

Então nossas duas soluções potenciais são 3 e 11. Devemos agora verificar que elas realmente são soluções.

$$
\begin{aligned}\sqrt{2(\substitute{3})-6}&\wonder{=}1+\sqrt{\substitute{3}-2}&\sqrt{2(\substitute{11})-6}&\wonder{=}1+\sqrt{\substitute{11}-2} \\ \sqrt{6-6}&\wonder{=}1+\sqrt{1}&\sqrt{22-6}&\wonder{=}1+\sqrt{9} \\ \sqrt{0}&\wonder{=}1+1&\sqrt{16}&\wonder{=}1+3 \\ 0&\reject{=}2&4&\confirm{=}4\end{aligned}
$$

Portanto, 11 é a única solução. O conjunto solução é $\{11\}$.

##

**Exercício**

Qual é a fórmula do discriminante?

**Exercício**

Existe algum tipo de equação do 2º grau em que a fórmula de Bhaskara não é a melhor ferramenta a ser usada?

**Exercício**

Dada uma equação do 2º grau, a fórmula de Bhaskara sempre levará você a duas soluções?

##
