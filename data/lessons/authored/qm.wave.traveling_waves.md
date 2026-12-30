# Ondas viajantes e a equação de onda linear

Perturbações mecânicas em cordas tensionadas, ondulações de pressão acústica no ar e pulsos eletromagnéticos transversais no vácuo transportam energia e momento sem transporte líquido de matéria. Sempre que as forças restauradoras são lineares no deslocamento e a dispersão é desprezível, o campo obedece à equação de onda linear unidimensional. Medições em cordas esticadas, guias de onda acústicos e linhas de transmissão de micro-ondas confirmam que perfis arbitrários de pequena amplitude viajam sem distorção a uma velocidade $v$ fixada pelo meio, fornecendo a base tanto para a óptica clássica quanto para as ondas de matéria quânticas.

## Parâmetros da onda harmônica e velocidade de fase

Uma onda plana monocromática que se move no sentido $+x$ tem fase $\phi(x,t) = kx - \omega t + \phi_0$, com número de onda $k = 2\pi/\lambda$ e frequência angular $\omega = 2\pi f$. Mantendo a fase constante ($\mathrm{d}\phi = 0$), obtém-se a velocidade de fase $v = \omega/k = f\lambda$. Trocar o sinal temporal para $kx + \omega t + \phi_0$ inverte a propagação para $-x$.

## Velocidade da onda a partir da rigidez e da inércia do meio

Para uma corda tensionada de tração $T$ e densidade linear de massa $\mu$, a segunda lei de Newton fixa $v = \sqrt{T/\mu}$. Em um fluido de módulo de compressibilidade $B$ e densidade de massa $\rho$, o som longitudinal viaja a $v = \sqrt{B/\rho}$. Em todo meio linear, $v^2$ é igual a um módulo elástico restaurador dividido por uma densidade inercial.

## Transporte de energia e potência da onda

Cada elemento da corda oscila transversalmente com velocidade de pico $\omega A$. Fazendo a média da energia cinética mais a energia potencial elástica ao longo de um período, obtém-se a potência média no tempo $P = \frac{1}{2}\mu v \omega^2 A^2$, que varia quadraticamente tanto com a amplitude $A$ quanto com a frequência angular $\omega$.

## Definição

No espaço unidimensional $x \in \mathbb{R}$ e no tempo $t \ge 0$, o deslocamento transversal $y(x,t)$ (unidade SI $\mathrm{m}$, dimensão $L$) obedece a
$$\frac{\partial^2 y}{\partial t^2} = v^2 \frac{\partial^2 y}{\partial x^2}$$
com velocidade de onda $v > 0$ ($\mathrm{m/s}$, dimensão $L T^{-1}$). Ondas harmônicas $y(x,t) = A\cos(kx - \omega t + \phi_0)$ carregam amplitude $A > 0$ ($\mathrm{m}$), número de onda $k = 2\pi/\lambda$ ($\mathrm{rad/m}$), frequência angular $\omega = 2\pi f$ ($\mathrm{rad/s}$) e constante de fase $\phi_0$ ($\mathrm{rad}$). Valores positivos de $k$ e $\omega$ com sinal negativo indicam movimento no sentido $+x$.

## Dedução

Para um segmento de corda de comprimento $\Delta x$ e massa $\mu\Delta x$ sob tração $T$ com inclinação pequena $|\partial y/\partial x| \ll 1$, a tração vertical dá $F_y = T[\sin\theta(x+\Delta x) - \sin\theta(x)] \approx T(\partial^2 y/\partial x^2)\Delta x$. Igualando a $(\mu\Delta x)\partial^2 y/\partial t^2$, obtém-se $\partial^2 y/\partial t^2 = (T/\mu)\partial^2 y/\partial x^2$, fixando $v = \sqrt{T/\mu}$. Substituindo $y = A\cos(kx - \omega t)$, obtém-se $\omega = vk$.

## Exemplo resolvido

Um fio de aço ($\mu = 0{,}004\,\mathrm{kg/m}$) sob tração $T = 160\,\mathrm{N}$ conduz uma onda harmônica a $f = 250\,\mathrm{Hz}$. Determine $v$ e $\lambda$.

1. Velocidade: $v = \sqrt{T/\mu} = \sqrt{160/0{,}004} = \sqrt{40000} = 200\,\mathrm{m/s}$. Verificação de unidades: $\sqrt{(\mathrm{kg\cdot m/s^2})/(\mathrm{kg/m})} = \mathrm{m/s}$.
2. Comprimento de onda: $\lambda = v/f = 200/250 = 0{,}80\,\mathrm{m}$. Verificação de unidades: $(\mathrm{m/s})/\mathrm{s^{-1}} = \mathrm{m}$.

## Casos limites e validade

Quando $|\partial y/\partial x| \sim 1$, a linearização de pequenos ângulos falha e surge o encurtamento não linear. Quando $\omega \to 0$ (limite estático), $\partial^2 y/\partial x^2 = 0$ fornece uma corda reta em equilíbrio. Em comprimentos de onda próximos ao espaçamento atômico, a dispersão da rede discreta faz $v$ depender de $k$.

### Erro comum

Um erro comum é supor que dobrar a frequência $f$ dobra a velocidade de onda $v$ em uma corda fixa. Como $v = \sqrt{T/\mu}$ depende apenas da tração e da densidade de massa, dobrar $f$ reduz $\lambda = v/f$ pela metade, enquanto $v$ permanece inalterada.

## Conceitos relacionados

Esta aula se apoia em Dinâmica do oscilador harmônico simples e Equação de onda e solução de d'Alembert. Ela prepara Ondas estacionárias e harmônicos de contorno, Superposição de ondas e frequências de batimento e Desvios Doppler acústico e relativístico.
