# Escoamento de Stokes em baixo Reynolds e arrasto de Stokes

Quando o número de Reynolds é muito menor que um, as forças viscosas dominam a inércia e as equações de Navier-Stokes se reduzem às equações lineares de Stokes. O escoamento rastejante é reversível no sentido de que inverter o movimento de contorno inverte o escoamento, e a geometria determina o arrasto de forma notavelmente simples. Para uma esfera em um fluido em repouso ilimitado, Stokes encontrou o arrasto $F = 6\pi\mu R U$, um resultado fundamental para sedimentação, transporte de aerossóis e dispositivos microfluídicos. A hipótese de escoamento rastejante falha quando o número de Reynolds se aproxima da ordem de um, quando a inércia da esteira e os termos não lineares se tornam significativos.

## Arrasto de Stokes em uma esfera

Uma esfera rígida de raio $R$ transladando a uma velocidade $U$ através de um fluido newtoniano em repouso ilimitado de viscosidade $\mu$ no limite de escoamento rastejante experimenta um arrasto
$$F = 6\pi\mu R U.$$
Com viscosidade $\mu = 10\text{ mPa s} = 10^{-2}\text{ Pa s}$, raio $R = 1\text{ mm} = 10^{-3}\text{ m}$ e velocidade $U = 1\text{ mm/s} = 10^{-3}\text{ m/s}$, $F = 6\pi(10^{-2})(10^{-3})(10^{-3}) = 1{,}885\times10^{-7}\text{ N} = 188{,}50\text{ nN}$. O arrasto é proporcional à viscosidade, ao raio e à velocidade, e não ao quadrado da velocidade; essa linearidade é a marca do escoamento rastejante e significa que a dissipação de energia por distância é $F$.

## Velocidade terminal de sedimentação

Uma pequena esfera com excesso de densidade $\Delta\rho = \rho_p - \rho_f$ sedimentando em escoamento rastejante atinge a velocidade terminal quando o peso aparente se equilibra com o arrasto de Stokes:
$$\frac{4}{3}\pi R^3\Delta\rho g = 6\pi\mu R U_t \quad\Rightarrow\quad U_t = \frac{2R^2\Delta\rho g}{9\mu}.$$
Com raio $R = 0{,}10\text{ mm}$, excesso de densidade $1000\text{ kg/m}^3$ e viscosidade $10\text{ mPa s}$, $U_t = 2(1{,}0\times10^{-4})^2(1000)(9{,}81)/[9(0{,}010)] = 2{,}18\times10^{-3}\text{ m/s} = 2{,}18\text{ mm/s}$. A velocidade de sedimentação escala com o quadrado do raio, de modo que dobrar o tamanho da partícula quadruplica a velocidade terminal no regime de Stokes. O resultado pressupõe que a partícula é isolada, esférica e pequena o suficiente para que o número de Reynolds da partícula permaneça bem abaixo de um.

## Escoamento rastejante ao redor de uma esfera

No escoamento de Stokes ao redor de uma esfera de raio $R$ mantida fixa em uma corrente uniforme $U$ ao longo do eixo, a componente radial da velocidade é
$$u_r(r,\theta) = U\cos\theta\left(1 - \frac{3R}{2r} + \frac{R^3}{2r^3}\right).$$
Para $U = 10\text{ mm/s}$, $R = 1\text{ mm}$, $r = 2\text{ mm}$ e $\theta = 60^\circ$, $R/r = 0{,}5$ e o colchete é $1 - 0{,}75 + 0{,}0625 = 0{,}3125$. Assim, $u_r = 10(0{,}5)(0{,}3125) = 1{,}56\text{ mm/s}$. Na superfície da esfera $r = R$ o colchete se anula para todos os ângulos, satisfazendo a condição de não penetração; longe dela, $r\to\infty$, o colchete tende a um e o escoamento recupera a corrente uniforme. A componente tangencial também se anula na superfície, impondo a condição de não deslizamento na solução completa de Stokes.

## Definições e equações governantes

Para escoamento estacionário incompressível de um fluido newtoniano com densidade e viscosidade constantes, a equação de quantidade de movimento de Navier-Stokes é $\rho(\mathbf{u}\cdot\nabla)\mathbf{u} = -\nabla p + \mu\nabla^2\mathbf{u}$. Adimensionalizando com escala de velocidade $U$ e escala de comprimento $L$, mostra-se que a razão entre os termos inerciais e viscosos é o número de Reynolds $Re = \rho U L/\mu$. Quando $Re \ll 1$, a negligência do termo inercial é assintoticamente justificada e as equações de Stokes $0 = -\nabla p + \mu\nabla^2\mathbf{u}$ com $\nabla\cdot\mathbf{u} = 0$ governam o escoamento. Tomando o divergente da equação de Stokes obtém-se $\nabla^2 p = 0$, de modo que a pressão é harmônica; o campo de velocidade satisfaz a equação biharmônica. Como as equações são lineares e reversíveis, o escoamento de Stokes não apresenta assimetria de esteira na topologia das linhas de corrente para um corpo isolado em um fluido ilimitado (embora as setas das linhas de corrente se invertam). Resolvendo a função de corrente biharmônica para uma esfera em corrente uniforme com condições de não deslizamento e de campo distante, obtém-se o campo de velocidade começando por $u_r = U\cos\theta(1 - 3R/(2r) + R^3/(2r^3))$ e o arrasto $F = 6\pi\mu R U$. Integrando a tensão sobre a superfície da esfera, obtém-se um terço do arrasto proveniente da pressão e dois terços da tensão de cisalhamento viscosa. Para a sedimentação terminal, equilibre o peso submerso $(4/3)\pi R^3\Delta\rho g$ com esse arrasto e resolva para $U_t$.

## Dedução

Introduza a função de corrente em coordenadas polares esféricas e busque uma solução da equação biharmônica com uma corrente uniforme no infinito, sem deslizamento e sem penetração em $r = R$. A velocidade radial se obtém da função de corrente como $u_r = (1/(r^2\sin\theta))\partial\psi/\partial\theta$, o que fornece os termos de decaimento $1/r$ e $1/r^3$ uma vez imposta a condição de não deslizamento. Substituindo o campo de velocidade no tensor de tensões newtoniano e integrando a tração sobre a esfera, obtém-se $F = 6\pi\mu R U$; uma verificação dimensional mostra que $\mu$ tem unidades Pa s = kg/(m s), multiplicado por $R$ em m e $U$ em m/s resulta em kg m/s² = N. Para a sedimentação, a força resultante para baixo sobre uma esfera de densidade $\rho_p$ em um fluido de densidade $\rho_f$ é o peso menos o empuxo $(4/3)\pi R^3(\rho_p - \rho_f)g$. Na velocidade terminal a aceleração se anula e o arrasto iguala essa força resultante. Igualando $6\pi\mu R U_t$ a $(4/3)\pi R^3\Delta\rho g$, cancelam-se $\pi$ e um $R$, restando $U_t = 2R^2\Delta\rho g/(9\mu)$.

## Exemplo resolvido

Uma esfera de raio $1\text{ mm}$ se move a $1\text{ mm/s}$ através de um fluido com viscosidade $10\text{ mPa s}$. Encontre seu arrasto de Stokes. Uma esfera de raio $0{,}10\text{ mm}$ tem excesso de densidade $1000\text{ kg/m}^3$ em um fluido de viscosidade $10\text{ mPa s}$; encontre sua velocidade terminal de sedimentação. Para $U = 10\text{ mm/s}$, $R = 1\text{ mm}$, encontre a velocidade radial em $r = 2\text{ mm}$ e $\theta = 60^\circ$.
1. Arrasto: $F = 6\pi(0{,}010)(0{,}001)(0{,}001) = 1{,}885\times10^{-7}\text{ N} = 188{,}50\text{ nN}$.
2. Velocidade terminal: $U_t = 2(1{,}0\times10^{-4})^2(1000)(9{,}81)/(9\times0{,}010) = 2{,}18\text{ mm/s}$ (quando o raio é $0{,}10\text{ mm}$).
3. Velocidade radial da esfera de Stokes: $R/r = 0{,}5$, colchete $= 1 - 0{,}75 + 0{,}0625 = 0{,}3125$, $u_r = 10(0{,}5)(0{,}3125) = 1{,}56\text{ mm/s}$.
Para o Passo 2, $U_t = 2{,}18\text{ mm/s}$ pressupõe que o número de Reynolds da partícula $Re = \rho U (2R)/\mu \ll 1$; com densidade próxima à da água, ele é da ordem de $10^{-1}$ ou menor para essa escala micrométrica.

## Contraexemplo

Um estudante aplica o arrasto de Stokes a um grão de cascalho de $5\text{ mm}$ caindo a $1\text{ m/s}$ na água e prevê um arrasto de $6\pi(10^{-3})(0{,}005)(1) \approx 9{,}4\times10^{-5}\text{ N}$, enquanto o arrasto medido é muito maior. O número de Reynolds da partícula $\rho U(2R)/\mu \approx 1000(1)(0{,}01)/0{,}001 = 10^4$, de modo que a inércia domina e o escoamento se separa em uma esteira turbulenta; o arrasto de Stokes é inválido e aplica-se, em vez disso, o arrasto de forma que escala com $\rho U^2 R^2$. Outro contraexemplo é uma esfera próxima a uma parede ou a outra esfera: as interações hidrodinâmicas aumentam o arrasto acima do valor da esfera isolada, porque contornos com não deslizamento e lacunas estreitas acrescentam resistência viscosa. A hipótese de esfera isolada em fluido ilimitado é essencial.

## Erro comum

Usar o diâmetro onde o arrasto de Stokes exige o raio dobra ou reduz a força pela metade, dependendo da substituição; em $6\pi\mu R U$, $R$ é o raio e $U$ é a velocidade relativa. Confundir viscosidade dinâmica em mPa s com Pa s omite um fator de mil. Na sedimentação, inverter o excesso de densidade ou esquecer o empuxo e usar a densidade da partícula em vez da diferença de densidade fornece velocidade terminal errada quando a densidade do fluido não é desprezível. Por fim, estender o escoamento de Stokes a números de Reynolds finitos sem fatores de correção ignora o aumento inercial do arrasto de ordem $O(Re)$.

## Conceitos relacionados

Esta aula se baseia nas equações de Navier-Stokes para fluidos newtonianos e no transporte de vorticidade, estiramento e difusão viscosa. Ela fornece a base para a microhidrodinâmica, a sedimentação, o transporte de partículas brownianas e as aproximações de lubrificação.
