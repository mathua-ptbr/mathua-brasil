> Conteúdo obtido de [OpenStax Calculus Volume 1](https://openstax.org/books/calculus-volume-1/pages/1-introduction) por Gilbert Strang & Edwin "Jed" Herman, CC BY-NC-SA 4.0

## 4.1 Taxas relacionadas

### Objetivos de aprendizagem

- 4.1.1 Expressar grandezas que variam em termos de derivadas.
- 4.1.2 Encontrar relações entre as derivadas em um dado problema.
- 4.1.3 Usar a regra da cadeia para encontrar a taxa de variação de uma grandeza que depende da taxa de variação de outras grandezas.

Vimos que, para grandezas que variam ao longo do tempo, as taxas com que essas grandezas variam são dadas por derivadas. Se duas grandezas relacionadas variam ao longo do tempo, as taxas com que essas grandezas variam estão relacionadas. Por exemplo, se um balão está sendo enchido com ar, tanto o raio do balão quanto o volume do balão estão aumentando. Nesta seção, consideramos vários problemas nos quais duas ou mais grandezas relacionadas variam e estudamos como determinar a relação entre as taxas de variação dessas grandezas.

### Montando problemas de taxas relacionadas

Em muitas aplicações do mundo real, grandezas relacionadas variam em relação ao tempo. Por exemplo, se considerarmos novamente o exemplo do balão, podemos dizer que a taxa de variação do volume, $V,$ está relacionada à taxa de variação do raio, $r.$ Nesse caso, dizemos que $\frac{dV}{dt}$ e $\frac{dr}{dt}$ são taxas relacionadas porque *V* está relacionado a *r*. Aqui estudamos vários exemplos de grandezas relacionadas que variam em relação ao tempo e vemos como calcular uma taxa de variação a partir de outra taxa de variação.

### Exemplo 4.1

#### Enchendo um balão

Um balão esférico está sendo enchido com ar a uma taxa constante de $2{\ \text{cm}}^{3}\text{/}\text{seg}$ (Figura 4.2). Com que rapidez o raio está aumentando quando o raio é $3\ \text{cm}?$

![À medida que o balão é enchido com ar, tanto o raio quanto o volume aumentam em relação ao tempo.](/diagrams/calculus/4.2.png)

*Figura 4.2 À medida que o balão é enchido com ar, tanto o raio quanto o volume aumentam em relação ao tempo.*

#### Solução

O volume de uma esfera de raio $r$ centímetros é

$$
V = \frac{4}{3}\pi r^{3}\text{cm}^{3}.
$$

Como o balão está sendo enchido com ar, tanto o volume quanto o raio são funções do tempo. Portanto, $t$ segundos após começar a encher o balão com ar, o volume de ar no balão é

$$
V(t) = \frac{4}{3}\pi{\lbrack r(t)\rbrack}^{3}\text{cm}^{3}.
$$

Derivando ambos os lados dessa equação em relação ao tempo e aplicando a regra da cadeia, vemos que a taxa de variação do volume está relacionada à taxa de variação do raio pela equação

$$
V'(t) = 4\pi\left\lbrack {r(t)} \right\rbrack^{2}r'(t).
$$

O balão está sendo enchido com ar a uma taxa constante de 2 cm<sup>3</sup>/seg, então $V'(t) = 2{\ \text{cm}}^{3}\text{/}\text{seg}.$ Portanto,

$$
2\text{cm}^{3}\text{/}\text{seg} = \left( {4\pi\left\lbrack {r(t)} \right\rbrack^{2}\text{cm}^{2}} \right) \cdot \left( {r'(t)\text{cm/s}} \right)\text{,}
$$

o que implica

$$
r'(t) = \frac{1}{2\pi\left\lbrack {r(t)} \right\rbrack^{2}}\text{cm/seg}.
$$

Quando o raio $r = 3\ \text{cm,}$

$$
r'(t) = \frac{1}{18\pi}\text{cm/seg}.
$$

### Verificação 4.1

Qual é a taxa de variação instantânea do raio quando $r = 6\ \text{cm}?$

Antes de examinar outros exemplos, vamos delinear a estratégia de resolução de problemas que usaremos para resolver problemas de taxas relacionadas.

### Estratégia de resolução de problemas

#### Resolvendo um problema de taxas relacionadas

1.  Atribua símbolos a todas as variáveis envolvidas no problema. Faça uma figura, se for o caso.
2.  Enuncie, em termos das variáveis, as informações dadas e a taxa a ser determinada.
3.  Encontre uma equação que relacione as variáveis introduzidas no passo 1.
4.  Usando a regra da cadeia, derive ambos os lados da equação encontrada no passo 3 em relação à variável independente. Essa nova equação relacionará as derivadas.
5.  Substitua todos os valores conhecidos na equação do passo 4 e, em seguida, resolva para a taxa de variação desconhecida.

Observe que, ao resolver um problema de taxas relacionadas, é crucial não substituir os valores conhecidos cedo demais. Por exemplo, se o valor de uma grandeza que varia for substituído em uma equação antes de ambos os lados da equação serem derivados, então essa grandeza se comportará como uma constante e sua derivada não aparecerá na nova equação encontrada no passo 4. Examinamos esse possível erro no exemplo a seguir.

### Exemplos do processo

Vamos agora implementar a estratégia que acabamos de descrever para resolver vários problemas de taxas relacionadas. O primeiro exemplo envolve um avião voando sobre nós. A relação que estamos estudando é entre a velocidade do avião e a taxa com que a distância entre o avião e uma pessoa no solo está variando.

### Exemplo 4.2

#### Um avião voando a uma altitude constante

Um avião voa sobre nós a uma altitude constante de $4000\ \text{pés}.$ Um homem observa o avião de uma posição a $3000\ \text{pés}$ da base de uma torre de rádio. O avião voa horizontalmente afastando-se do homem. Se o avião voa a uma taxa de $600\ \text{pés/seg},$ a que taxa a distância entre o homem e o avião está aumentando quando o avião passa sobre a torre de rádio?

#### Solução

Passo 1. Faça um desenho, introduzindo variáveis para representar as diferentes grandezas envolvidas.

![Um avião voa a uma altura constante de 4000 pés. A distância entre a pessoa e o avião e a distância entre a pessoa e o ponto no solo diretamente abaixo do avião estão variando. Denotamos essas grandezas pelas variáveis s e x, respectivamente.](/diagrams/calculus/airplane-triangle.svg)

*Figura 4.3 Um avião voa a uma altura constante de 4000 pés. A distância entre a pessoa e o avião e a distância entre a pessoa e o ponto no solo diretamente abaixo do avião estão variando. Denotamos essas grandezas pelas variáveis $s$ e $x,$ respectivamente.*

Como mostrado, $x$ denota a distância entre o homem e a posição no solo diretamente abaixo do avião. A variável $s$ denota a distância entre o homem e o avião. Observe que tanto $x$ quanto $s$ são funções do tempo. Não introduzimos uma variável para a altura do avião porque ela permanece a uma altitude constante de $4000\ \text{pés}.$ Como a altura de um objeto acima do solo é medida como a menor distância entre o objeto e o solo, o segmento de reta de comprimento 4000 pés é perpendicular ao segmento de reta de comprimento $x$ pés, formando um triângulo retângulo.

Passo 2. Como $x$ denota a distância horizontal entre o homem e o ponto no solo abaixo do avião, $dx\text{/}dt$ representa a velocidade do avião. Foi-nos dito que a velocidade do avião é 600 pés/seg. Portanto, $\frac{dx}{dt} = 600$ pés/seg. Como nos pedem para encontrar a taxa de variação da distância entre o homem e o avião quando o avião está diretamente sobre a torre de rádio, precisamos encontrar $ds\text{/}dt$ quando $x = 3000\ \text{pés}.$

Passo 3. A partir da figura, podemos usar o teorema de Pitágoras para escrever uma equação que relacione $x$ e $s\text{:}$

$$
\left\lbrack {x(t)} \right\rbrack^{2} + 4000^{2} = \left\lbrack {s(t)} \right\rbrack^{2}.
$$

Passo 4. Derivando essa equação em relação ao tempo e usando o fato de que a derivada de uma constante é zero, chegamos à equação

$$
x\frac{dx}{dt} = s\frac{ds}{dt}.
$$

Passo 5. Encontre a taxa com que a distância entre o homem e o avião está aumentando quando o avião está diretamente sobre a torre de rádio. Isto é, encontre $\frac{ds}{dt}$ quando $x = 3000\ \text{pés}.$ Como a velocidade do avião é $600\ \text{pés/seg},$ sabemos que $\frac{dx}{dt} = 600\ \text{pés/seg}.$ Não nos foi dado um valor explícito para $s;$ no entanto, como estamos tentando encontrar $\frac{ds}{dt}$ quando $x = 3000\ \text{pés},$ podemos usar o teorema de Pitágoras para determinar a distância $s$ quando $x = 3000$ e a altura é $4000\ \text{pés}.$ Resolvendo a equação

$$
3000^{2} + 4000^{2} = s^{2}
$$

para $s,$ temos $s = 5000\ \text{pés}$ no instante de interesse. Usando esses valores, concluímos que $ds\text{/}dt$ é solução da equação

$$
(3000)(600) = (5000) \cdot \frac{ds}{dt}.
$$

Portanto,

$$
\frac{ds}{dt} = \frac{3000 \cdot 600}{5000} = 360\ \text{pés/seg}.
$$

*Observação*: Ao resolver problemas de taxas relacionadas, é importante não substituir valores para as variáveis cedo demais. Por exemplo, no passo 3, relacionamos as grandezas variáveis $x(t)$ e $s(t)$ pela equação

$$
\left\lbrack {x(t)} \right\rbrack^{2} + 4000^{2} = \left\lbrack {s(t)} \right\rbrack^{2}.
$$

Como o avião permanece a uma altura constante, não é necessário introduzir uma variável para a altura, e podemos usar a constante 4000 para denotar essa grandeza. No entanto, as outras duas grandezas estão variando. Se tivéssemos substituído por engano $x(t) = 3000$ na equação antes de derivar, nossa equação teria sido

$$
3000^{2} + 4000^{2} = \left\lbrack {s(t)} \right\rbrack^{2}.
$$

Após derivar, nossa equação se tornaria

$$
0 = s(t)\frac{ds}{dt}.
$$

Como resultado, concluiríamos incorretamente que $\frac{ds}{dt} = 0.$

### Verificação 4.2

Qual é a velocidade do avião se a distância entre a pessoa e o avião está aumentando a uma taxa de $300\ \text{pés/seg}?$

Voltamos agora ao problema que envolve o lançamento do foguete do início do capítulo.

### Exemplo 4.3

#### Abertura do capítulo: um lançamento de foguete

![Uma foto de um foguete decolando.](/diagrams/calculus/4.4.png)

*Figura 4.4 (crédito: modificação do trabalho de Steve Jurvetson, Wikimedia Commons)*

Um foguete é lançado de modo que sobe verticalmente. Uma câmera é posicionada a $5000\ \text{pés}$ da plataforma de lançamento. Quando o foguete está a $1000\ \text{pés}$ acima da plataforma de lançamento, sua velocidade é $600\ \text{pés/seg}.$ Encontre a taxa de variação necessária do ângulo da câmera em função do tempo para que ela permaneça focada no foguete.

#### Solução

Passo 1. Faça um desenho introduzindo as variáveis.

![Uma câmera é posicionada a 5000 pés da plataforma de lançamento do foguete. A altura do foguete e o ângulo da câmera estão variando em relação ao tempo. Denotamos essas grandezas pelas variáveis h e θ, respectivamente.](/diagrams/calculus/4.5.png)

*Figura 4.5 Uma câmera é posicionada a 5000 pés da plataforma de lançamento do foguete. A altura do foguete e o ângulo da câmera estão variando em relação ao tempo. Denotamos essas grandezas pelas variáveis $h$ e $\theta,$ respectivamente.*

Seja $h$ a altura do foguete acima da plataforma de lançamento e $\theta$ o ângulo entre a lente da câmera e o solo.

Passo 2. Estamos tentando encontrar a taxa de variação do ângulo da câmera em relação ao tempo quando o foguete está a 1000 pés do solo. Isto é, precisamos encontrar $\frac{d\theta}{dt}$ quando $h = 1000\ \text{pés}.$ Nesse instante, sabemos que a velocidade do foguete é $\frac{dh}{dt} = 600\ \text{pés/seg}.$

Passo 3. Agora precisamos encontrar uma equação que relacione as duas grandezas que variam em relação ao tempo: $h$ e $\theta.$ Como podemos criar tal equação? Usando o fato de que desenhamos um triângulo retângulo, é natural pensar em funções trigonométricas. Lembre-se de que $\text{tan}\theta$ é a razão entre o comprimento do cateto oposto do triângulo e o comprimento do cateto adjacente. Assim, temos

$$
\text{tan}\theta = \frac{h}{5000}.
$$

Isso nos dá a equação

$$
h = 5000\text{tan}\theta.
$$

Passo 4. Derivando essa equação em relação ao tempo $t,$ obtemos

$$
\frac{dh}{dt} = 5000\text{sec}^{2}\theta\frac{d\theta}{dt}.
$$

Passo 5. Queremos encontrar $\frac{d\theta}{dt}$ quando $h = 1000\ \text{pés}.$ Nesse instante, sabemos que $\frac{dh}{dt} = 600\ \text{pés/seg}.$ Precisamos determinar $\text{sec}^{2}\theta.$ Lembre-se de que $\text{sec}\theta$ é a razão entre o comprimento da hipotenusa e o comprimento do cateto adjacente. Sabemos que o comprimento do cateto adjacente é $5000\ \text{pés}.$ Para determinar o comprimento da hipotenusa, usamos o teorema de Pitágoras, em que o comprimento de um cateto é $5000\ \text{pés},$ o comprimento do outro cateto é $h = 1000\ \text{pés},$ e o comprimento da hipotenusa é $c$ pés, como mostrado na figura a seguir.

Vemos que

$$
1000^{2} + 5000^{2} = c^{2}
$$

e concluímos que a hipotenusa é

$$
c = 1000\sqrt{26}\ \text{pés}.
$$

Portanto, quando $h = 1000,$ temos

$$
\text{sec}^{2}\theta = \left( \frac{1000\sqrt{26}}{5000} \right)^{2} = \frac{26}{25}.
$$

Lembre-se, do passo 4, de que a equação que relaciona $\frac{d\theta}{dt}$ aos nossos valores conhecidos é

$$
\frac{dh}{dt} = 5000\text{sec}^{2}\theta\frac{d\theta}{dt}.
$$

Quando $h = 1000\ \text{pés},$ sabemos que $\frac{dh}{dt} = 600\ \text{pés/seg}$ e $\text{sec}^{2}\theta = \frac{26}{25}.$ Substituindo esses valores na equação anterior, chegamos à equação

$$
600 = 5000\left( \frac{26}{25} \right)\frac{d\theta}{dt}\text{.}
$$

Portanto, $\frac{d\theta}{dt} = \frac{3}{26}\ \text{rad/seg}.$

### Verificação 4.3

Qual taxa de variação é necessária para o ângulo de elevação da câmera se a câmera for colocada no solo a uma distância de $4000\ \text{pés}$ da plataforma de lançamento e a velocidade do foguete for 500 pés/seg quando o foguete está a $2000\ \text{pés}$ do solo?

No próximo exemplo, consideramos água escoando de um funil em forma de cone. Comparamos a taxa com que o nível da água no cone está diminuindo com a taxa com que o volume de água está diminuindo.

### Exemplo 4.4

#### Água escoando de um funil

A água está escoando pelo fundo de um funil em forma de cone a uma taxa de $0.0{3\ \text{pés}}^{3}\text{/seg}.$ A altura do funil é 2 pés e o raio no topo do funil é $1\ \text{pé}.$ A que taxa a altura da água no funil está variando quando a altura da água é $\frac{1}{2}\ \text{pé}?$

#### Solução

Passo 1: Faça um desenho introduzindo as variáveis.

![A água está escoando de um funil de altura 2 pés e raio 1 pé. A altura da água e o raio da água estão variando ao longo do tempo. Denotamos essas grandezas pelas variáveis h e r, respectivamente.](/diagrams/calculus/4.6.png)

*Figura 4.6 A água está escoando de um funil de altura 2 pés e raio 1 pé. A altura da água e o raio da água estão variando ao longo do tempo. Denotamos essas grandezas pelas variáveis $h$ e $r,$ respectivamente.*

Seja $h$ a altura da água no funil, $r$ o raio da água em sua superfície e $V$ o volume da água.

Passo 2: Precisamos determinar $\frac{dh}{dt}$ quando $h = \frac{1}{2}\ \text{pé}.$ Sabemos que $\frac{dV}{dt} = -0.03\ \text{pés}^{3}\text{/seg}.$

Passo 3: O volume de água no cone é

$$
V = \frac{1}{3}\pi r^{2}h.
$$

A partir da figura, vemos que temos triângulos semelhantes. Portanto, a razão entre os lados nos dois triângulos é a mesma. Logo, $\frac{r}{h} = \frac{1}{2}$ ou $r = \frac{h}{2}.$ Usando esse fato, a equação do volume pode ser simplificada para

$$
V = \frac{1}{3}\pi\left( \frac{h}{2} \right)^{2}h = \frac{\pi}{12} h^{3}.
$$

Passo 4: Aplicando a regra da cadeia ao derivar ambos os lados dessa equação em relação ao tempo $t,$ obtemos

$$
\frac{dV}{dt} = \frac{\pi}{4} h^{2}\frac{dh}{dt}.
$$

Passo 5: Queremos encontrar $\frac{dh}{dt}$ quando $h = \frac{1}{2}\ \text{pé}.$ Como a água está saindo a uma taxa de $0.0{3\ \text{pés}}^{3}\text{/seg},$ sabemos que $\frac{dV}{dt} = -0.03{\ \text{pés}}^{3}\text{/seg}.$ Portanto,

$$
-0.03 = \frac{\pi}{4}\left( \frac{1}{2} \right)^{2}\frac{dh}{dt},
$$

o que implica

$$
-0.03 = \frac{\pi}{16}\ \frac{dh}{dt}.
$$

Segue que

$$
\frac{dh}{dt} = - \frac{0.48}{\pi} = -0.153\ \text{pés/seg}.
$$

### Verificação 4.4

A que taxa a altura da água está variando quando a altura da água é $\frac{1}{4}\ \text{pé}?$
