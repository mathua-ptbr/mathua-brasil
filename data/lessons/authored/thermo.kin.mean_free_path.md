# Seção de choque de colisão, caminho livre médio e transporte

As moléculas do ar se movem a quase $500\text{ m/s}$, mas um perfume aberto do outro lado de uma sala leva minutos para chegar. As moléculas não voam sem obstáculos pela sala: elas colidem bilhões de vezes por segundo, executando um passeio aleatório com passos minúsculos de comprimento $\lambda$ — o **caminho livre médio**. Combinando $\lambda$ com a velocidade média $\langle v \rangle$, prevê-se a viscosidade, a difusão e a condutividade térmica dos gases diretamente a partir do diâmetro molecular $d$, o que leva à célebre previsão de Maxwell de que a viscosidade de um gás é independente da pressão.

## Seção de choque de colisão de esferas rígidas e caminho livre médio

Duas esferas rígidas de diâmetro $d$ colidem sempre que seus centros passam a uma distância menor que $d$, o que define a **seção de choque de colisão** $\sigma = \pi d^2$. Levando em conta o movimento relativo de parceiras com distribuição de Maxwell-Boltzmann ($\langle v_{\text{rel}} \rangle = \sqrt{2}\langle v \rangle$), obtém-se o **caminho livre médio**:
$$\lambda = \frac{1}{\sqrt{2}\,n_{\text{num}}\sigma} = \frac{k_B T}{\sqrt{2}\,\pi d^2 P}.$$

## Frequência média de colisão e tempo de colisão

Uma molécula que se move à velocidade média $\langle v \rangle$ sofre colisões a uma taxa média $z$ e com um tempo livre médio $\tau$:
$$z = \frac{\langle v \rangle}{\lambda} = \sqrt{2}\,n_{\text{num}}\sigma\langle v \rangle, \qquad \tau = \frac{1}{z} = \frac{\lambda}{\langle v \rangle}.$$
O **número de Knudsen** adimensional $\text{Kn} = \lambda / L$ compara $\lambda$ com o tamanho $L$ do recipiente.

## Coeficientes de transporte cinético para viscosidade e difusão

A teoria elementar de transporte pelo caminho livre médio fornece a autodifusão $D$, a viscosidade dinâmica $\eta$ e a condutividade térmica $k$:
$$D \approx \frac{1}{3}\langle v \rangle \lambda, \qquad \eta \approx \frac{1}{3}\rho \langle v \rangle \lambda = \frac{m\langle v \rangle}{3\sqrt{2}\,\sigma}, \qquad k \approx \frac{1}{3}\frac{N}{V} c_v \langle v \rangle \lambda.$$
Notavelmente, a densidade $\rho = m n_{\text{num}}$ cancela o $1/n_{\text{num}}$ presente em $\lambda$, o que torna $\eta$ e $k$ independentes da pressão em amplas faixas!

## Definição

A **seção de choque de colisão** $\sigma = \pi d^2$ tem unidade SI $\text{m}^2$, o **caminho livre médio** $\lambda$ tem unidade $\text{m}$, a **frequência de colisão** $z$ tem unidade $\text{s}^{-1}$, o **coeficiente de difusão** $D$ tem unidade $\text{m}^2/\text{s}$ e a **viscosidade dinâmica** $\eta$ tem unidade $\text{Pa}\cdot\text{s} = \text{kg/(m}\cdot\text{s)}$.

## Dedução

Acompanhe uma molécula-alvo de diâmetro $d$ que se move à velocidade relativa média $\langle v_{\text{rel}} \rangle$ através de um gás de densidade numérica $n_{\text{num}}$. No tempo $\Delta t$, seu cilindro de exclusão de raio $d$ varre o volume $\pi d^2 \langle v_{\text{rel}} \rangle \Delta t$, encontrando em média $n_{\text{num}} \pi d^2 \langle v_{\text{rel}} \rangle \Delta t$ parceiras. Para duas velocidades maxwellianas independentes $\mathbf{v}_1$ e $\mathbf{v}_2$, $\langle |\mathbf{v}_1 - \mathbf{v}_2|^2 \rangle = \langle v_1^2 \rangle + \langle v_2^2 \rangle = 2\langle v^2 \rangle$, logo $\langle v_{\text{rel}} \rangle = \sqrt{2}\langle v \rangle$. Dividindo a distância percorrida $\langle v \rangle \Delta t$ pelo número de colisões, obtém-se $\lambda = 1 / (\sqrt{2} n_{\text{num}} \pi d^2)$. No escoamento de cisalhamento $u_x(z)$, as camadas a um caminho livre médio acima e abaixo do plano $z$ carregam um fluxo de momento $\Pi_{xz} \approx -\frac{1}{3}\rho \langle v \rangle \lambda (du_x/dz)$, o que fornece $\eta \approx \frac{1}{3}\rho \langle v \rangle \lambda$.

## Exemplo resolvido

Um gás tem densidade numérica $n_{\text{num}} = 2,50 \times 10^{25}\text{ m}^{-3}$, diâmetro molecular $d = 3,00 \times 10^{-10}\text{ m}$ e velocidade média $\langle v \rangle = 480\text{ m/s}$. Calcule $\sigma$, $\lambda$ e a frequência de colisão $z$.

Primeiro, calcule a seção de choque:
$$\sigma = \pi d^2 = \pi (3,00 \times 10^{-10}\text{ m})^2 = 2,827 \times 10^{-19}\text{ m}^2.$$
Em seguida, o caminho livre médio e a taxa de colisão são
$$\lambda = \frac{1}{\sqrt{2}(2,50 \times 10^{25})(2,827 \times 10^{-19})} = 1,00 \times 10^{-7}\text{ m} = 100\text{ nm},$$
$$z = \frac{\langle v \rangle}{\lambda} = \frac{480\text{ m/s}}{1,00 \times 10^{-7}\text{ m}} = 4,80 \times 10^9\text{ s}^{-1}.$$
Verificação dimensional: $1/(\text{m}^{-3}\cdot\text{m}^2) = \text{m}$, e $(\text{m/s})/\text{m} = \text{s}^{-1}$.

## Casos limites e validade

No limite de alto vácuo ($P \to 0$, $\text{Kn} = \lambda/L \gg 1$), as moléculas atingem as paredes muito mais frequentemente do que umas às outras (escoamento molecular livre) e $\eta$ finalmente cai proporcionalmente a $P$, porque $L$ substitui $\lambda$. Em pressões muito altas, nas quais $\lambda \sim d$, a teoria cinética de colisões binárias falha e correlações de fluidos densos passam a governar a viscosidade.

### Erro comum

Usar o *raio* molecular $r = d/2$ em $\pi r^2$ em vez do diâmetro $d$ em $\sigma = \pi d^2 = 4\pi r^2$ subestima a seção de choque de colisão por um fator de 4 e superestima o caminho livre médio por um fator de 4.

## Conceitos relacionados

Esta aula se baseia na distribuição de velocidades de Maxwell-Boltzmann. Ela dá suporte direto à hipótese do contínuo e ao número de Knudsen.
