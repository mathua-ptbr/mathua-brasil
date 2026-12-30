# Números de semelhança de Reynolds, Mach e Froude

A semelhança dinâmica exige que modelo e protótipo tenham os mesmos valores dos grupos adimensionais que governam as equações governantes. O número de Reynolds compara a inércia com as forças viscosas, o número de Mach compara a velocidade do escoamento com a velocidade do som e o número de Froude compara a inércia com as forças de ondas gravitacionais. Cada número identifica qual efeito físico domina e qual pode ser desprezado em um regime limite. Em muitos problemas práticos, dois parâmetros de semelhança não podem ser ambos satisfeitos entre modelo e protótipo sem alterar o fluido ou a gravidade, então os engenheiros escolhem o dominante.

## Número de Reynolds e semelhança viscosa

O número de Reynolds é
$$Re = \frac{\rho U L}{\mu} = \frac{UL}{\nu}.$$
Para água com densidade $\rho = 1000\text{ kg/m}^3$, viscosidade $\mu = 1\text{ mPa s} = 1,0\times10^{-3}\text{ Pa s}$, velocidade $U = 2,0\text{ m/s}$ e comprimento $L = 100\text{ mm} = 0,10\text{ m}$, $Re = 1000(2,0)(0,10)/(1,0\times10^{-3}) = 2,00\times10^5$. Valores abaixo de aproximadamente 2000 em escoamento em tubulação sugerem comportamento laminar, enquanto valores mais altos indicam turbulência; a transição exata depende do nível de perturbação e da geometria. Em $Re$ baixo, a viscosidade domina e aplica-se o escoamento de Stokes, enquanto em $Re$ alto aparecem camadas limite delgadas e escoamento externo invíscido.

## Número de Mach e compressibilidade

O número de Mach compara a velocidade do escoamento com a velocidade local do som:
$$M = \frac{U}{c},\qquad c = \sqrt{\gamma R T}$$
para um gás caloricamente perfeito com razão de calores específicos $\gamma$ e constante do gás $R$. Para ar a $T = 300\text{ K}$ com $\gamma = 1,4$ e $R = 287\text{ J/(kg K)}$, $c = \sqrt{1,4(287)(300)} = 347,19\text{ m/s}$. A $U = 100\text{ m/s}$, $M = 100/347,19 = 0,288$. Escoamentos com $M < 0,3$ são geralmente tratados como incompressíveis porque as variações de densidade ficam abaixo de alguns por cento, enquanto escoamentos transônicos e supersônicos próximos e acima de $M = 1$ exigem compressibilidade, ondas de choque e leques de expansão.

## Número de Froude e escoamento com superfície livre

Para escoamentos com superfície livre, as ondas gravitacionais fornecem o mecanismo restaurador e o número de Froude compara a inércia com a gravidade:
$$Fr = \frac{U}{\sqrt{gh}},$$
onde $h$ é uma profundidade característica. Com velocidade em canal aberto $U = 3,0\text{ m/s}$ e profundidade $h = 0,50\text{ m}$, $Fr = 3,0/\sqrt{9,81(0,50)} = 1,36$. O escoamento subcrítico tem $Fr < 1$ e as ondas gravitacionais podem viajar a montante; o escoamento supercrítico tem $Fr > 1$ e as perturbações não podem se propagar a montante sem um ressalto. O escoamento crítico em $Fr = 1$ corresponde à velocidade da onda em águas rasas igual à velocidade do escoamento e é comumente usado como seção de controle no projeto de canais abertos.

## Definições e equações governantes

Adimensionalize a equação de Navier-Stokes incompressível com escala de velocidade $U$, escala de comprimento $L$ e escala de tempo $L/U$. A equação do momento torna-se $\partial_t\mathbf{u}^* + (\mathbf{u}^*\cdot\nabla^*)\mathbf{u}^* = -\nabla^* p^* + (1/Re)\nabla^{*2}\mathbf{u}^* + (1/Fr^2)\mathbf{b}^*$ em um campo gravitacional, onde $Re = \rho U L/\mu$ multiplica o termo viscoso na forma recíproca e $Fr = U/\sqrt{gL}$ multiplica a gravidade. Dois escoamentos geometricamente semelhantes com os mesmos números de Reynolds e Froude satisfazem a mesma equação adimensional e as mesmas condições de contorno, de modo que os coeficientes de força adimensionais e os padrões de escoamento são idênticos. A compressibilidade introduz o número de Mach $M = U/c$ porque a densidade deixa de ser constante; as equações do momento e da energia compressíveis em forma adimensional contêm $M$ e $Re$, e a velocidade do som $c = \sqrt{\gamma R T}$ estabelece o acoplamento pressão-densidade. Para um escoamento com superfície livre em águas rasas, $Fr = U/\sqrt{gh}$ é a razão entre a velocidade do escoamento e a velocidade das ondas gravitacionais longas; se $Fr < 1$ as ondas podem se propagar a montante e se $Fr > 1$ não podem. Para escoamento de gás em torno de um corpo em baixo número de Mach com $\Delta\rho/\rho \sim M^2$, as variações de densidade são desprezíveis abaixo de cerca de $M = 0,3$, o que justifica a aproximação incompressível. Igualar Re entre um modelo em canal de água e um navio em escala real geralmente exige alterar a velocidade do modelo ou a viscosidade do fluido, enquanto igualar Fr fixa a velocidade do modelo; os dois não podem em geral ser igualados simultaneamente no mesmo fluido em escalas diferentes, razão pela qual modelos de navios são ensaiados com Fr igualado e extrapolados para correção viscosa usando Re.

## Dedução

Escale cada coordenada espacial por $L$, a velocidade por $U$ e a pressão por $\rho U^2$. A derivada material escala como $U^2/L$, o termo viscoso como $\mu U/(\rho L^2)$ se dividido pela densidade, e sua razão é $(U^2/L)/(\nu U/L^2) = UL/\nu = Re$. Para um gás, perturbações de pressão causam variações relativas de densidade da ordem de $(U/c)^2 = M^2$ porque a relação isentrópica dá $p \propto \rho^\gamma$ e a impedância acústica linearizada dá $\delta p \sim \rho c U$; compare a pressão dinâmica $\rho U^2$ com $\rho c^2$ para ver $M^2$. O tempo de compressão de um elemento de fluido de tamanho $L$ é $L/U$, enquanto o tempo de trânsito acústico é $L/c$; sua razão é $U/c = M$. Para escoamento em canal aberto, ondas gravitacionais lineares em águas rasas viajam a $\sqrt{gh}$ a partir das equações de águas rasas $\partial_t h + \partial_x(hu) = 0$ e $\partial_t u + u\partial_x u + g\partial_x h = 0$. As velocidades características são $u \pm \sqrt{gh}$; quando $|u| > \sqrt{gh}$ ambas as características têm o mesmo sinal e a informação não pode viajar a montante. Dividindo pela velocidade da onda obtém-se $Fr$, como enunciado.

## Exemplo resolvido

Água com densidade $1000\text{ kg/m}^3$ e viscosidade $1\text{ mPa s}$ escoa a $2\text{ m/s}$ em torno de um corpo de $100\text{{ mm}}$. Encontre $Re$. Ar a $300\text{ K}$ move-se a $100\text{ m/s}$; encontre seu número de Mach. Um canal aberto escoa a $3\text{ m/s}$ com profundidade $0,5\text{ m}$; encontre seu número de Froude.
1. Número de Reynolds: $Re = 1000(2,0)(0,10)/10^{-3} = 2,00\times10^5$.
2. Velocidade do som: $c = \sqrt{1,4(287)(300)} = 347,19\text{ m/s}$, então $M = 100/347,19 = 0,288$.
3. Velocidade da onda gravitacional: $\sqrt{gh} = \sqrt{9,81(0,50)} = 2,214\text{ m/s}$, então $Fr = 3,0/2,214 = 1,36$.
O primeiro escoamento está em Re alto, o segundo é um escoamento subsônico do tipo incompressível e o terceiro é um escoamento supercrítico com superfície livre.

## Contraexemplo

Um estudante iguala apenas o número de Froude entre um modelo de navio em escala 1:50 e um navio em escala real e assume que o arrasto viscoso escala de forma idêntica. Com número de Froude igual, a velocidade do modelo é $1/\sqrt{50}$ da escala real, o que aumenta a razão do número de Reynolds do modelo e deixa o arrasto viscoso da camada limite relativamente mais importante no modelo. O arrasto de onda escala com $Fr$, mas o arrasto viscoso escala com $Re$; ignorar a discrepância de Reynolds leva a uma previsão incorreta da resistência total. Outro contraexemplo é escalar um ensaio de aerofólio em túnel de vento com Mach constante mas número de Reynolds diferente; as posições das ondas de choque podem coincidir enquanto a espessura da camada limite e a transição diferem, alterando o arrasto e o comportamento de estol.

## Erro comum

Usar viscosidade cinemática onde cabe a viscosidade dinâmica sem multiplicar pela densidade, ou misturar milímetros e metros, desloca $Re$ por potências de dez. Para a velocidade do som, esquecer a raiz quadrada ou usar graus Celsius como temperatura absoluta produz absurdos; $T$ deve estar em kelvin. No número de Froude, usar um comprimento sem relação com a profundidade para escoamento em canal aberto ou omitir a gravidade invalida a interpretação da velocidade da onda. Por fim, tratar um escoamento a Mach 0,8 como incompressível por ser subsônico é errado; a compressibilidade importa bem abaixo de Mach 1.

## Conceitos relacionados

Esta aula baseia-se em Análise dimensional e teorema Pi de Buckingham e nas Equações de Navier-Stokes para fluidos newtonianos. Ela fornece a base para a teoria da camada limite, a dinâmica de gases compressíveis e a semelhança de modelos hidráulicos.
