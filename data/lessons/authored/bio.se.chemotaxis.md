# Quimiotaxia de Keller-Segel e agregação celular

Células como bactérias e fungos mucilaginosos se movem em direção a atrativos químicos que elas mesmas secretam. Por um lado, a difusão espalha a densidade celular; por outro, a quimiotaxia concentra as células em direção ao atrativo de maior concentração. O modelo de Keller-Segel captura essa competição e prevê uma massa crítica abaixo da qual as células se dispersam e acima da qual a densidade pode se concentrar sem limite em duas dimensões.

## Hipóteses do modelo

Seja $\rho(x,t)\ge 0$ a densidade celular e $c(x,t)\ge 0$ a concentração do atrativo químico em $\mathbb{R}^2$. As equações de Keller-Segel são $\partial_t\rho=D\Delta\rho-\chi\nabla\cdot(\rho\nabla c)$ e $\partial_t c=D_c\Delta c+k\rho-\mu c$, ou, na simplificação parabólica-elíptica, $0=D_c\Delta c+k\rho-\mu c$. Os parâmetros são a difusividade celular $D>0$, a sensibilidade quimiotática $\chi>0$, a difusividade do atrativo $D_c>0$, a produção $k>0$ e o decaimento $\mu\ge 0$. O modelo assume densidades contínuas, difusão isotrópica e um fluxo quimiotático linear $J=-\chi\rho\nabla c$, e despreza o crescimento e a morte celular na escala de tempo da agregação.

## Modelo de quimiotaxia de Keller-Segel

A equação das células é $\partial_t\rho=D\Delta\rho-\chi\nabla\cdot(\rho\nabla c)$. O primeiro termo é a difusão de Fick no sentido decrescente do gradiente de densidade celular. O segundo é a quimiotaxia: as células se movem no sentido crescente do gradiente do atrativo com fluxo $-\chi\rho\nabla c$, e o divergente negativo faz com que se acumulem onde $-\nabla\cdot J_{\text{chemo}}=\chi\nabla\cdot(\rho\nabla c)$ é positivo. A equação do atrativo equilibra a difusão $D_c\Delta c$, a produção $k\rho$ pelas células e a degradação linear $-\mu c$. Em um pico isolado de atrativo, o gradiente aponta para dentro, de modo que o fluxo quimiotático entra no pico e pode acentuar a densidade celular. A difusão se opõe à localização, suavizando o pico de células. É necessário que existam gradientes espaciais para que a quimiotaxia atue; um atrativo uniforme produz fluxo direcionado nulo, pois $\nabla c=0$.

## Dedução

### Massa crítica em duas dimensões

Considere a versão parabólica-elíptica com $D_c\Delta c=\mu c-k\rho$ longe de fontes pontuais. Tomando o divergente do balanço de fluxo e reescalonando, identificam-se perfis estacionários radiais com um núcleo singular. Em duas dimensões, a solução fundamental do laplaciano é logarítmica e a competição entre difusão e quimiotaxia define uma massa crítica $M_c=\frac{8\pi D}{\chi}$ no modelo clássico de Keller-Segel em todo o plano. Se a massa total de células $M=\int\rho\,dx$ for menor que $M_c$, as soluções permanecem globais e se espalham ou se estabilizam para dados adequados; se $M>M_c$, a quimiotaxia atrativa pode superar a difusão e explodir em tempo finito no modelo ideal. Aumentar $D$ eleva $M_c$, porque a difusão dispersa com mais força; aumentar $\chi$ reduz $M_c$, porque a atração quimiotática é mais intensa. O fator $8\pi$ vem do núcleo logarítmico bidimensional e é específico da variante clássica do modelo.

## Número de Péclet quimiotático

Para comparar o transporte quimiotático direcionado com o transporte difusivo ao longo de uma escala de comprimento $L$, forme a razão adimensional $Pe=\frac{\chi\rho L}{D}$ usando uma densidade celular característica $\rho$, um comprimento $L$ e a sensibilidade $\chi$. Em um escalonamento em que a velocidade de deriva quimiotática é $\chi|\nabla c|$ com escala de gradiente $\Delta c/L$, a razão entre o fluxo quimiotático do tipo advectivo $\chi\rho|\nabla c|$ e o fluxo difusivo $D\rho/L$ se reduz a um número de Péclet quimiotático quando expressa com um fator de gradiente apropriado. Nesta aula usamos a definição operacional $Pe=\chi\rho L/D$ para um gradiente de magnitude $L^{-1}$ em unidades escalonadas. Valores $Pe\ll 1$ significam que a difusão domina e as células permanecem dispersas; valores $Pe\gg 1$ significam que a quimiotaxia direcionada domina ao longo do comprimento escolhido. Em $Pe=1$, os dois mecanismos de transporte são comparáveis.

## Exemplo resolvido

Tome $D=4$, $\chi=2$, $\rho=10$ e uma magnitude de gradiente $g=3$ em unidades compatíveis. A magnitude do fluxo quimiotático é $|J|=\chi\rho g=2\cdot 10\cdot 3=60$. A massa crítica em duas dimensões é $M_c=\frac{8\pi D}{\chi}=\frac{8\cdot 3.1416\cdot 4}{2}\approx 50.27$. Se uma colônia de massa $M=30$ está abaixo desse limiar, a difusão domina globalmente no modelo ideal; se $M=80$ o excede, o modelo ideal prevê possível agregação e concentração de massa em tempo finito. Com comprimento $L=5$, o número de Péclet é $Pe=\chi\rho L/D=2\cdot 10\cdot 5/4=25\gg 1$, indicando que a quimiotaxia direcionada domina nessa escala de comprimento.

## Contraexemplo e limitações

A massa crítica $M_c=8\pi D/\chi$ depende da dimensão, da forma precisa do modelo e da definição do núcleo do atrativo. Em três dimensões, o núcleo do laplaciano é diferente e o comportamento do limiar muda. Em um domínio limitado com condições de contorno de fluxo nulo, o sistema parabólico-elíptico tem uma massa crítica ligada à geometria do domínio e existem estados estacionários mesmo quando a massa total é grande, porque as restrições de contorno impedem a explosão. A lei de fluxo linear $J=-\chi\rho\nabla c$ falha na saturação dos receptores ou em gradientes muito íngremes. Por fim, a explosão em tempo finito é uma característica matemática do modelo contínuo, não uma densidade infinita literal no tecido, onde volume excluído, morte celular e saturação não linear a regularizam.

### Erro comum

Os estudantes frequentemente pensam que a quimiotaxia move as células no sentido decrescente do gradiente ou ao longo do gradiente de densidade celular. As células se movem no sentido crescente do gradiente do atrativo; o fluxo é proporcional a $-\rho\nabla c$. Outro erro é usar $M_c=8\pi\chi/D$, invertendo a dependência em relação à difusão e à sensibilidade; uma difusão mais forte deveria tornar a agregação mais difícil e elevar $M_c$. Por fim, podem tratar $Pe$ como um parâmetro fixo independente da escala; ele muda com a densidade e o comprimento escolhidos.

## Conceitos relacionados

Esta aula se apoia na difusão de Fisher-KPP e no divergente. Ela conduz à formação de padrões, à morfogênese do desenvolvimento e a modelos matemáticos de ordenação celular.
