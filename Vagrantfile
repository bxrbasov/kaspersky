Vagrant.configure("2") do |config|
  # Используем официальный образ Rocky Linux 9
  config.vm.box = "rockylinux/9"
  
  # Настройка провайдера VirtualBox
  config.vm.provider "virtualbox" do |vb|
    vb.memory = "2048"
    vb.cpus = 2
    vb.name = "microservice"
  end

  # Настройка сети (доступ с хоста по localhost:8080)
  config.vm.network "forwarded_port", guest: 8080, host: 8080, auto_correct: true
  
  # Настройка провижининга с помощью Ansible
  config.vm.provision "ansible" do |ansible|
    ansible.playbook = "ansible/playbook.yml"
    ansible.extra_vars = {
      microservice_run_in_container: false
    }
  end
end